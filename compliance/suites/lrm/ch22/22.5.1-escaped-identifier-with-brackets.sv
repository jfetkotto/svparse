// lrm: 22.5.1 5.6.1
// expect: pass
// A bracket or comma of an escaped identifier is a character of it, up to the
// white space that ends it, and not part of a macro use in it.
`define I 3
`define ADD(a, b) a``b
`define NAME(N) \f(``N``,1) 
`define CALL(N) \f``N``(4) 
module top;
  localparam int `NAME(3) = 5;
  localparam int `CALL(3) = 6;
  if (`NAME(`I) != 5) $error("brackets around the use");
  if (`CALL(`I) != 6) $error("a bracket after the use");
  if (`NAME(`ADD(, 3)) != 5) $error("a use with arguments");
endmodule
