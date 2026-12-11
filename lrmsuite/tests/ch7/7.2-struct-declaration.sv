// lrm: 7.2
// expect: pass
module m;
  struct { int a; logic [3:0] b; real c; string d; } s1;
  typedef struct { byte x, y; int z; } xyz_t;
  xyz_t s2;
  struct { xyz_t inner; int w; } s3;
  initial begin
    s1.a = 1; s1.b = 4'hF; s1.c = 1.5; s1.d = "x";
    s2.x = 1; s3.inner.y = 2; s3.w = 3;
  end
endmodule
