// lrm: 33.4.1 33.4
// expect: pass
// A configuration names its design and then gives rules, in any order.
module top; sub u (); sub v (); endmodule
module sub #(parameter int P = 1) (); endmodule
config cfg;
  design work.top;
  default liblist work;
  instance top.u use work.sub;
endconfig : cfg
