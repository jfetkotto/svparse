// lrm: 3.10
// expect: pass
// A configuration names the top cell and how its instances are bound.
module leaf; endmodule
module top; leaf u (); endmodule
config cfg;
  design top;
  default liblist work;
endconfig
