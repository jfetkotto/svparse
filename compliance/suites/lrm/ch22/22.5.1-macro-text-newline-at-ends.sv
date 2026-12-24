// lrm: 22.5.1
// expect: pass
// A backslash-newline is a newline of the expanded text, also before its first
// token and after its last, so what stands there is not joined to it.
`define FIRST \
  _v
`define LAST foo \

`define ONLY \

`define USES foo`FIRST; foo```FIRST``2; `LAST``_v3; foo`ONLY``_v4;
module top;
  typedef int foo;
  `USES
  initial _v = _v2 + _v3 + _v4;
endmodule
