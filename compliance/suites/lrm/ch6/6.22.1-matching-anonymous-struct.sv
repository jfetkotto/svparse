// lrm: 6.22.1
// expect: pass
// An anonymous struct matches itself among objects of one declaration and
// no other.
module m;
  struct packed {int A; int B;} AB1, AB2;
  struct packed {int A; int B;} AB3;
  if (type(AB1) != type(AB2)) $error("same declaration");
  if (type(AB1) == type(AB3)) $error("another declaration");
endmodule
