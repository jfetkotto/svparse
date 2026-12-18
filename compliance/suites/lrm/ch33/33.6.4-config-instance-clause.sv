// lrm: 33.6.4
// expect: pass
module top; sub u (); endmodule
module sub; endmodule
config cfg;
  design top;
  default liblist work;
  instance top.u use work.sub;
endconfig
