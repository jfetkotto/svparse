// lrm: 23.4 23.6 23.10.1
// expect: pass
// c is an instance in inner, which the module around it does not see.
module leaf #(parameter int P = 1) ();
  int m;
  if (P != 2) $error("the defparam of inner sets it");
endmodule
module top;
  module inner;
    leaf c ();
    defparam c.P = 2;
    initial c.m = 1;
  endmodule
  inner u ();
endmodule
