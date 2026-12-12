// lrm: 8.29
// expect: pass
module m;
  class C; int x; endclass
  C c;
  initial begin
    c = new;
    c = null;
    c = new;
  end
endmodule
