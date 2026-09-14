## INV-1y0s — Every finding locates itself

Every finding names the file and the line of the comment it reports.

## INV-6dmi — No comments in source

Source files contain no comments except those .silence/config.json allows.

## INV-7f9o — Only allowed comments pass

silence check reports every comment unless the text after its comment marker begins with a prefix allowed by .silence/config.json. Without that file every comment is reported.

## INV-pkl9 — Configuration is strict

A .silence/config.json that does not parse, holds a key silence does not know, or allows an empty prefix stops the check with an error naming the file before any source is scanned.
