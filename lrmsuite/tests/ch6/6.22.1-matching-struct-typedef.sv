// lrm: 6.22.1
// expect: pass
module m;
  typedef struct packed {int A; int B;} AB_t;
  AB_t AB1; AB_t AB2;
  typedef struct packed {int A; int B;} otherAB_t;
  otherAB_t AB3;
  if (type(AB1) != type(AB2)) $error("same typedef");
  if (type(AB1) == type(AB3)) $error("another typedef");
endmodule
