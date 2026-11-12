#include <stdint.h>
int novacord_run(const char *html);
void novacord_reply(uintptr_t view, const char *script);
void novacord_close(void);
void novacord_export(uintptr_t view, int id, const char *contents);
