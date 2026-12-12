// lrm: 3.13
// expect: pass
// Different name spaces: a module name, a variable and a label may share a name.
module a; endmodule
module m;
  int a;
  initial begin : a2 end
  a inst ();
endmodule
