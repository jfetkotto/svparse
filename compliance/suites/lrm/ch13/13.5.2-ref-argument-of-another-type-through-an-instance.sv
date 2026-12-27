// lrm: 13.5.2, 23.10
// expect: error
// kind: semantic
// error-line: 16
interface i #(int N = 8);
  function automatic void f(ref logic [N-1:0] x);
    x = '0;
  endfunction
endinterface
module m;
  logic [7:0] v;
  i u ();
  i #(4) w ();
  initial begin
    u.f(v);
    w.f(v);
  end
endmodule
