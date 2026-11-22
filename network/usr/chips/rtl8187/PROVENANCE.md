# RTL8187L and RTL8187B USB receivers

The Go driver uses the register definitions, RF initialization, gain and channel tables from FreeBSD urtw(4), pinned at `9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd`. The RTL8225z2 on either MAC uses the 95-entry gain table named `urtw_8225v2b_rxgain` in FreeBSD. Its values match the z2 table used on both revisions in wifit3. [FreeBSD register definitions](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/usb/wlan/if_urtwreg.h) · [FreeBSD driver and tables](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/usb/wlan/if_urtw.c)

The USB IDs and their initial MAC family hints come from the upstream Python registry. The probe checks the silicon revision because some early B adapters share an L device ID. The L receives on bulk endpoint 0x81 with a 16-byte descriptor after the frame. The B receives on 0x83 with a 20-byte descriptor. Both include a four-byte FCS in the length. [wifit3 registry](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8187/__init__.py) · [wifit3 receive format](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8187/rx.py)

Regenerate the tables from the repository root with the two FreeBSD files in the first directory and the pinned Python profile in the second argument.

```sh
python3 tools/regtable/gen_rtl8187.py /path/to/freebsd/sys/dev/usb/wlan \
    /path/to/wifit3/src/wifit3/chips/rtl8187/__init__.py \
    network/usr/chips/rtl8187/tables_gen.go
```

The register and bulk endpoint tests exercise startup, capture, tuning, recovery and shutdown. Physical capture on an RTL8187 adapter is pending.

## FreeBSD license

```text
Copyright (c) 2008 Weongyo Jeong <weongyo@FreeBSD.org>

Permission to use, copy, modify, and distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```
