// lrm: C.4 C.4.1 C.4.2
// expect: pass
module sub #(parameter int P = 1) (); endmodule
module m;
  logic a;
  sub u ();
  defparam u.P = 2;
  initial begin
    assign a = 1;
    deassign a;
  end
endmodule
