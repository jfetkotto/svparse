// lrm: 22.5.1
// expect: pass
// `` delimits lexical tokens, so a macro usage written beside one is a usage,
// also where the longer name is a macro too.
`define BASE 1
`define PRE foo
`define PRE_a wrong
`define NAME(arg) `PRE``_``arg
`define EMPTY
`define CLOSE(arg) x``arg``y
module top;
  localparam int foo_a = 3;
  localparam int xy = 4;
  if (`NAME(a) != 3) $error("a usage before a paste");
  if (`CLOSE(`EMPTY) != 4) $error("a usage that expands to nothing");
endmodule
