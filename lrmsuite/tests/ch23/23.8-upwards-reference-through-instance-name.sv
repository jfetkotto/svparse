// lrm: 23.8
// expect: pass
module leaf; initial parent.v = 1; endmodule
module parent;
  int v;
  leaf l ();
endmodule
module top;
  parent parent ();
endmodule
