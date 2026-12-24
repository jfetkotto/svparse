// lrm: 22.5.1
// expect: pass
// A macro use passed to a formal is expanded after it is substituted, also where
// the paste before it has nothing on its left.
`define NAME foo
`define JOIN(a, b) a``b
`define PRE(n, pre=) pre``n
`define ENDS(a, b) a``b``_t
`define THREE(a, b, c) a``b``c
`define LEAD ```NAME
module top;
  localparam int foo = 3;
  localparam int foo_t = 4;
  localparam int NAME = 5;
  localparam int NAME_t = 6;
  if (`JOIN(, `NAME) != 3) $error("an empty argument");
  if (`PRE(`NAME) != 3) $error("an empty default");
  if (`ENDS(, `NAME) != 4) $error("text after it");
  if (`THREE(, , `NAME) != 3) $error("two empty arguments");
  if (`LEAD != 3) $error("a paste that starts the text");
endmodule
