// lrm: 14.7 23.9
// expect: pass
// In a checker, a variable of a generate region belongs to the checker and
// hides the module's clocking block there; one of a loop or case generate
// block hides it inside that block.
typedef struct packed { logic x; logic y; } s_t;
module m (input logic clk, input logic a);
  clocking cbz @(posedge clk); input a; endclocking
  clocking cby @(posedge clk); input a; endclocking
  clocking cbw @(posedge clk); input a; endclocking
  checker c1 (logic e);
    generate
      s_t cbz;
    endgenerate
    logic r1, r2, r3;
    always_ff @(posedge e) r1 <= cbz.x;
    for (genvar i = 0; i < 1; i++) begin : lp
      s_t cby;
      always_ff @(posedge e) r2 <= cby.y;
    end
    case (1)
      1: begin : cs
        s_t cbw;
        always_ff @(posedge e) r3 <= cbw.x;
      end
    endcase
  endchecker
  c1 u (clk);
  initial $display(cbz.a, cby.a, cbw.a);
endmodule
