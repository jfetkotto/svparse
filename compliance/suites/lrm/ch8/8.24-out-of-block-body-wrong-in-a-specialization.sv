// lrm: 10.9, 8.24
// expect: error
// kind: semantic
// error-line: 10
class c #(int N = 3);
  extern function void f();
endclass
function void c::f();
  int e [N];
  e = '{1, 2, 3};
endfunction
module m;
  c h = new;
  c #(2) k = new;
endmodule
