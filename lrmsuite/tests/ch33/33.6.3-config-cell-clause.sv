// lrm: 33.6.3
// expect: pass
module top; sub u (); endmodule
module sub; endmodule
config cfg;
  design top;
  default liblist work;
  cell sub use work.sub;
endconfig
