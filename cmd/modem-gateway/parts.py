"""Planning estimate for standard 8-bit concatenation headers. Read one reply on stdin."""
import sys

DEFAULT = set("@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./"
              "0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿"
              "abcdefghijklmnopqrstuvwxyzäöñüà")
EXTENSION = set("\f^{}\\[~]|€")


def estimate(text):
    gsm = all(c in DEFAULT or c in EXTENSION for c in text)
    if gsm:
        units = [1 + (c in EXTENSION) for c in text]
        single, multiple = 160, 153
    else:
        units = [1 + (ord(c) > 65535) for c in text]
        single, multiple = 70, 67
    size = sum(units)
    capacity = single if size <= single else multiple
    count, remaining = 0, 0
    for width in units:
        if width > remaining:
            count += 1
            remaining = capacity
        remaining -= width
    return ('GSM-7' if gsm else 'UTF-16', size, count)


if __name__ == '__main__':
    print(*estimate(sys.stdin.read()), sep='\t')
