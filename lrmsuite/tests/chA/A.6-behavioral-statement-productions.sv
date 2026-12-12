// lrm: A.6
// expect: pass
module m;
  int a, b;
  logic clk;
  initial begin
    a = 1;
    if (a) b = 2;
    case (a) 1: b = 3; endcase
    for (int i = 0; i < 2; i++) b++;
    @(posedge clk) b = 0;
    fork b = 1; join
    disable fork;
  end
endmodule
