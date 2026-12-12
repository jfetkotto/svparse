// lrm: 21.2.1.1 21.2.1
// expect: pass
// Each format specifier prints its argument in a radix or form.
module m;
  int i = 5;
  logic [7:0] v = 8'h41;
  initial begin
    $display("%d %b %o %h %c %s %e %f %g %t", i, v, v, v, v, "s", 1.5, 1.5, 1.5, $time);
  end
endmodule
