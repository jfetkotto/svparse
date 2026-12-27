// lrm: 7.3.1
// expect: error
// kind: semantic
// error-line: 6
class c #(int N = 5);
  typedef union packed { logic [N-1:0] a; logic [4:0] b; } u_t;
endclass
module m;
  c #(5)::u_t x;
  c #(3)::u_t y;
endmodule
