// lrm: A.6.11 A.6.12
// expect: pass
module m (input logic clk);
  logic a, b;
  clocking cb @(posedge clk);
    default input #1step output #1;
    input a;
    output negedge b;
    inout c = a;
  endclocking
  default clocking cb;
  global clocking g @(clk); endclocking
  initial begin
    randsequence (main)
      main : x y;
      x : { } | { } := 2;
      y : repeat (2) x | if (a) x else x | case (a) 0: x; default: x; endcase | rand join (0.5) x x;
    endsequence
  end
endmodule
