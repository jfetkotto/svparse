// lrm: 23.4 20.10.1
// expect: error
// kind: semantic
// error-line: 8
// Nothing instantiates inner, which has no ports: it has one instance, inner.
module outer #(parameter int N = 1) ();
  module inner #(parameter int P = N + 1) ();
    if (P == 5) $error("the value of the outer instance");
  endmodule
endmodule
module top;
  outer #(4) a ();
endmodule
