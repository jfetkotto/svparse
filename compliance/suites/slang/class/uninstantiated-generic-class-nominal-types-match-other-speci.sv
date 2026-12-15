
class D #(type U = int);
  U u;
endclass

class C #(int N = 4, type T = int);
  typedef struct { int a; } s_t;
  typedef struct { T value; logic [N-1:0] v; } srec_t;
  typedef union { T value; int v; } urec_t;
  typedef struct { D#(T) d; } drec_t;
  typedef struct { urec_t u; } nest_t;
  typedef enum { A, B = N } e_t;
  class Inner; endclass

  s_t s;
  srec_t srecs[$];
  urec_t urecs[$];
  drec_t drecs;
  nest_t n;
  e_t e;
  Inner in;

  function void f(C#() o, C#(N) o2);
    s = o.s;
    srecs = o.srecs;
    srecs = o2.srecs;
    urecs = o.urecs;
    drecs = o.drecs;
    n = o.n;
    e = o.e;
    in = o.in;
  endfunction
endclass

module top;
endmodule
