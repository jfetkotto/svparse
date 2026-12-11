// lrm: 10.5 10.6
// expect: pass
module m;
  logic a, b;
  wire w;
  initial begin
    assign a = 1;
    deassign a;
    force a = 0;
    release a;
    force w = 1'b1;
    release w;
  end
endmodule
