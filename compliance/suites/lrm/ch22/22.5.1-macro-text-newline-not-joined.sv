// lrm: 22.5.1
// expect: error
// kind: semantic
// error-line: 12
// The newline that starts the text of FIRST keeps foo and _v apart, so there is
// no foo_v.
`define FIRST \
  _v
`define DECL(a) typedef int a; a```FIRST;
module top;
  `DECL(foo)
  initial foo_v = 1;
endmodule
