// lrm: 13.5.2, 8.25
// expect: pass
class c #(int N = 1);
  function automatic void f(ref logic [N-1:0] x);
    x = '0;
  endfunction
  static function automatic void g(ref logic [N-1:0] x);
    x = '0;
  endfunction
endclass
interface i #(int N = 1);
  function automatic void f(ref logic [N-1:0] x);
    x = '0;
  endfunction
endinterface
module m;
  logic [7:0] v;
  c #(8) h = new;
  i #(8) u ();
  initial begin
    h.f(v);
    c #(8)::g(v);
    u.f(v);
  end
endmodule
