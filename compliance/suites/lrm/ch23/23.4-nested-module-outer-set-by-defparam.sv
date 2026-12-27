// lrm: 23.4 23.10.1
// expect: pass
// The outer values are those a defparam gives, for the outer instance and for the
// nested one.
module outer #(parameter int N = 1, parameter int M = 1) ();
  module inner #(parameter int P = N, parameter int D = 1) ();
    if (N + M != 5) $error("a parameter of the outer module");
    if (P + M != 5 && P != 9) $error("a default from it");
    if (P == 9 && D + M != 5) $error("a defparam from it");
  endmodule
  inner u ();
  inner v ();
  defparam v.P = 9;
  defparam v.D = N;
endmodule
module top;
  outer a ();
  outer b ();
  defparam a.N = 2;
  defparam a.M = 3;
  defparam b.N = 3;
  defparam b.M = 2;
endmodule
