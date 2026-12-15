
class C #(type T = int);
  typedef struct { int a; } s_t;
  typedef enum { A, B } e_t;
  s_t s;
  e_t e;
  function void f(C#(real) o);
    s = o.s;
    e = o.e;
  endfunction
endclass

module top;
  C#(int) c;
endmodule
