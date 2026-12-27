// lrm: 23.4
// expect: pass
// A module two levels in reads the parameters of both around it, each of the
// instance it is in.
module outer #(parameter int N = 1, parameter int M = 1) ();
  module middle #(parameter int P = 1) ();
    module inner;
      if (N + M != 5) $error("the outermost module");
      if (P != 2 * N) $error("the module between");
    endmodule
    inner u ();
  endmodule
  middle #(2 * N) u ();
endmodule
module top;
  outer #(2, 3) a ();
  outer #(3, 2) b ();
endmodule
