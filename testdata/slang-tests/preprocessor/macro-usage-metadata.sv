
`define FOO 1
int a = `FOO;
`undef FOO
`define BAR(x) x
int b = `BAR(2);
`undef MISSING
