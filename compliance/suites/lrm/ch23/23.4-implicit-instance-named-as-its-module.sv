// lrm: 23.4 23.6 23.10.1
// expect: pass
// The instance is called inner, by which a defparam and other names reach it.
module top;
  module inner #(parameter int P = 1) ();
    int q [P];
    if (P != 4) $error("the defparam sets the parameter of the instance");
  endmodule
  defparam inner.P = 4;
  int a [4];
  initial begin
    a = inner.q;
    top.inner.q = a;
  end
endmodule
