//go:build linux && cgo

#include "native.h"
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <gdk/gdkkeysyms.h>
#include <string.h>

extern void novacord_message(uintptr_t, char *);
extern void novacord_export_result(uintptr_t, int, int, char *);
static GtkWidget *window;
typedef struct { WebKitWebView *view; int id; char *contents; } Export;
typedef struct { WebKitWebView *view; char *script; } Reply;

static gboolean deliver(gpointer data) {
    Reply *reply = data;
    webkit_web_view_evaluate_javascript(reply->view, reply->script, -1, NULL, NULL, NULL, NULL, NULL);
    g_object_unref(reply->view);
    g_free(reply->script);
    g_free(reply);
    return G_SOURCE_REMOVE;
}
void novacord_reply(uintptr_t view, const char *script) {
    Reply *reply = g_new0(Reply, 1);
    reply->view = (WebKitWebView *)view;
    reply->script = g_strdup(script);
    g_idle_add(deliver, reply);
}
static gboolean export_idle(gpointer data) {
    Export *request=data;
    gboolean saved=FALSE;
    GError *error=NULL;
    if(window) {
        GtkWidget *dialog=gtk_file_chooser_dialog_new("Entwurf exportieren", GTK_WINDOW(window), GTK_FILE_CHOOSER_ACTION_SAVE, "Abbrechen",GTK_RESPONSE_CANCEL,"Speichern",GTK_RESPONSE_ACCEPT,NULL);
        gtk_file_chooser_set_do_overwrite_confirmation(GTK_FILE_CHOOSER(dialog),TRUE);
        gtk_file_chooser_set_current_name(GTK_FILE_CHOOSER(dialog),"novacord-entwurf.json");
        if(gtk_dialog_run(GTK_DIALOG(dialog))==GTK_RESPONSE_ACCEPT) {
            char *path=gtk_file_chooser_get_filename(GTK_FILE_CHOOSER(dialog));
            saved=g_file_set_contents(path,request->contents,-1,&error);
            g_free(path);
        }
        gtk_widget_destroy(dialog);
    }
    novacord_export_result((uintptr_t)request->view,request->id,saved,error ? error->message : "");
    if(error)g_error_free(error);
    g_free(request->contents);g_free(request);
    return G_SOURCE_REMOVE;
}
void novacord_export(uintptr_t view,int id,const char *contents) {
    Export *request=g_new0(Export,1);request->view=(WebKitWebView *)view;request->id=id;request->contents=g_strdup(contents);
    g_idle_add(export_idle,request);
}
static void received(WebKitUserContentManager *manager, WebKitJavascriptResult *result, gpointer data) {
    char *json = jsc_value_to_string(webkit_javascript_result_get_js_value(result));
    g_object_ref(data);
    novacord_message((uintptr_t)data, json);
    g_free(json);
}
static gboolean context_menu(WebKitWebView *view, WebKitContextMenu *menu, GdkEvent *event, WebKitHitTestResult *hit, gpointer data) { return TRUE; }
static gboolean key_press(GtkWidget *widget, GdkEventKey *event, gpointer data) {
    return event->keyval == GDK_KEY_F5 || event->keyval == GDK_KEY_F12 || ((event->state & GDK_CONTROL_MASK) && (event->keyval == GDK_KEY_r || event->keyval == GDK_KEY_R));
}
static gboolean decide(WebKitWebView *view, WebKitPolicyDecision *decision, WebKitPolicyDecisionType type, gpointer data) {
    if (type == WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION || type == WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION) {
        WebKitNavigationAction *action = webkit_navigation_policy_decision_get_navigation_action(WEBKIT_NAVIGATION_POLICY_DECISION(decision));
        const char *uri = webkit_uri_request_get_uri(webkit_navigation_action_get_request(action));
        if (!g_str_has_prefix(uri, "novacord://studio/") && strcmp(uri, "about:blank") != 0) {
            if (webkit_navigation_action_is_user_gesture(action) && g_str_has_prefix(uri, "https://discord.com/developers/")) {
                g_app_info_launch_default_for_uri(uri, NULL, NULL);
            }
            webkit_policy_decision_ignore(decision);
            return TRUE;
        }
    }
    return FALSE;
}
static gboolean request_close(GtkWidget *widget, GdkEvent *event, gpointer data) {
    webkit_web_view_evaluate_javascript(WEBKIT_WEB_VIEW(data), "window.novacordRequestClose ? window.novacordRequestClose() : window.webkit.messageHandlers.novacord.postMessage(JSON.stringify({id:0,method:'CLOSE',url:'/app/close'}))", -1, NULL, NULL, NULL, NULL, NULL);
    return TRUE;
}
static gboolean close_idle(gpointer data) { if (window) gtk_widget_destroy(window); return G_SOURCE_REMOVE; }
void novacord_close(void) { g_idle_add(close_idle, NULL); }
static void destroyed(GtkWidget *widget, gpointer data) { window = NULL; gtk_main_quit(); }

int novacord_run(const char *html) {
    if (!gtk_init_check(NULL, NULL)) return 1;
    window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(window), "Novacord Studio");
    gtk_window_set_default_size(GTK_WINDOW(window), 1360, 900);
    WebKitWebContext *context = webkit_web_context_new_ephemeral();
    GtkWidget *view = webkit_web_view_new_with_context(context);
    g_object_unref(context);
    WebKitSettings *settings = webkit_web_view_get_settings(WEBKIT_WEB_VIEW(view));
    g_object_set(settings, "enable-developer-extras", FALSE, "enable-html5-local-storage", FALSE, NULL);
    GdkRGBA background = {0.067, 0.067, 0.075, 1};
    webkit_web_view_set_background_color(WEBKIT_WEB_VIEW(view), &background);
    WebKitUserContentManager *manager = webkit_web_view_get_user_content_manager(WEBKIT_WEB_VIEW(view));
    g_signal_connect(manager, "script-message-received::novacord", G_CALLBACK(received), view);
    webkit_user_content_manager_register_script_message_handler(manager, "novacord");
    g_signal_connect(view, "context-menu", G_CALLBACK(context_menu), NULL);
    g_signal_connect(view, "decide-policy", G_CALLBACK(decide), NULL);
    g_signal_connect(window, "key-press-event", G_CALLBACK(key_press), NULL);
    g_signal_connect(window, "delete-event", G_CALLBACK(request_close), view);
    g_signal_connect(window, "destroy", G_CALLBACK(destroyed), NULL);
    gtk_container_add(GTK_CONTAINER(window), view);
    webkit_web_view_load_html(WEBKIT_WEB_VIEW(view), html, "novacord://studio/");
    gtk_widget_show_all(window);
    gtk_main();
    return 0;
}
