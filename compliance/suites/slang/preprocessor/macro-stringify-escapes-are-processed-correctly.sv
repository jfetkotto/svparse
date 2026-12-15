
`define A(a) $error(`"`\`"a`\`"`")
`define B(a) $error(`"\"a\"`")
`A(foo);
`B(foo);
