// lrm: 13.8
// expect: pass
module m;
  class C #(int W = 8);
    static function logic [W-1:0] ones(); return '1; endfunction
    static function int width(); return W; endfunction
  endclass
  int a, b;
  logic [3:0] v;
  initial begin
    a = C#(8)::width();
    b = C#(4)::width();
    v = C#(4)::ones();
  end
endmodule
