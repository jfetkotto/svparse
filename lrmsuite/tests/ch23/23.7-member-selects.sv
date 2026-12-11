// lrm: 23.7
// expect: pass
module top;
  typedef struct { int a; struct { int b; } in; } s_t;
  s_t s;
  s_t arr [2];
  int n;
  initial begin
    n = s.a;
    n = s.in.b;
    n = arr[1].in.b;
  end
endmodule
