// lrm: A.2.2
// expect: pass
module m;
  typedef enum { A, B } e_t;
  typedef struct packed { logic a; logic b; } s_t;
  typedef union { int i; real r; } u_t;
  e_t e;
  s_t s;
  u_t u;
  string str;
  chandle ch;
  event ev;
endmodule
