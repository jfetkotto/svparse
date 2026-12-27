// lrm: 7.3.1
// expect: pass
module s #(parameter int N = 1, parameter type T = byte) ();
  typedef union packed { logic [N-1:0] a; logic [4:0] b; T c; } u_t;
  u_t x;
  struct packed { union packed { logic [4:0] b; logic [N-1:0] a; } u; logic v; } y;
  initial begin
    x.a = '1;
    y.u.a = x.c;
  end
endmodule
class c #(int N = 1);
  union packed { logic [N-1:0] a; logic [4:0] b; } x;
endclass
module m;
  s #(5, logic [4:0]) u ();
  c #(5) h = new;
endmodule
