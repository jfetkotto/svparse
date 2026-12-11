// lrm: 8.4 8.7
// expect: pass
module m;
  class C; int x = 5; endclass
  C a, b;
  initial begin
    C c = new;
    a = new;
    b = a;
    a = new();
    if (a == b) $display("same");
    if (a != null) $display("nonnull");
    a = null;
  end
endmodule
