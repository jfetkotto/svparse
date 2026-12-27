// lrm: 13.5.2, 8.25
// expect: error
// kind: semantic
// error-line: 16
class c #(int N = 8);
  function automatic void f(ref logic [N-1:0] x);
    x = '0;
  endfunction
endclass
module m;
  logic [7:0] v;
  c h = new;
  c #(4) k = new;
  initial begin
    h.f(v);
    k.f(v);
  end
endmodule
