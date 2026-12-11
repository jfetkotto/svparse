// lrm: 8.9
// expect: pass
module m;
  class C;
    static int count = 0;
    static const int MAX = 10;
    function new(); count++; endfunction
  endclass
  C a, b;
  initial begin
    a = new; b = new;
    $display(C::count, a.count);
  end
endmodule
