
`define TEST(VAL) `"""line1\
line2 - VAL\
line3 - backslash\\\
line4`""" // end of macro

string s = `TEST(FOO);
