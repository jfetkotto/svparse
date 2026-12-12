// lrm: 33.6.5
// expect: pass
module top; sub u (); endmodule
module sub; endmodule
config inner;
  design sub;
  default liblist work;
endconfig
config outer;
  design top;
  default liblist work;
  instance top.u use work.inner:config;
endconfig
