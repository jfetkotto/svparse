
module mod_sva_checks;

   logic a, b, c, d;
   logic clk_a, clk_d, clk_e1, clk_e2;
   logic clk_c, clk_p;

   clocking cb_prog @(posedge clk_p); endclocking

   clocking cb_checker @(posedge clk_c); endclocking

   default clocking cb @(posedge clk_d); endclocking

   sequence e4;
     @(posedge clk_a) $rose(b, @clk_a) ##1 c;
   endsequence
   a5_legal: assert property (
      @(posedge clk_a) disable iff (e4.triggered) a |=> b);
   a6_legal: assert property (
     @(posedge clk_a) disable iff ($rose(a, @clk_a)) a |=> b);

    assert property(@(posedge clk_a) e4.triggered);
      assert property($rose(a));
endmodule : mod_sva_checks
