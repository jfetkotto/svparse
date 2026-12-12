// lrm: 33.6
// expect: pass
module top; sub u (); endmodule
module sub; endmodule
config cfg;
  design work.top;
  default liblist work;
  cell work.sub use work.sub;
endconfig
