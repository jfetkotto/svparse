// lrm: 8.26.5
// expect: pass
module m;
  interface class I; endclass
  class C implements I; endclass
  I i; C c, d;
  initial begin
    c = new;
    i = c;
    if ($cast(d, i)) $display("ok");
  end
endmodule
