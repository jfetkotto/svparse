// lrm: C.4.2 C.4
// expect: pass
// Procedural assign and deassign are still legal on variables.
module m;
  logic a;
  initial begin
    assign a = 1;
    deassign a;
  end
endmodule
