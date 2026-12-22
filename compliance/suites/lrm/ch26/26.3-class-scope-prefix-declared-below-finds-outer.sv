// lrm: 26.3 8.23
// expect: pass
// The prefix of a class scope resolution is looked up among what is declared
// before it: above m's typedef a_t and class C, a_t is the compilation unit's
// typedef of C1 and C its class, so W is 1, T is int and X is 1. Below them
// they are m's own.
class C1;
  localparam int W = 1;
  typedef int T;
endclass
class C2;
  localparam int W = 2;
  typedef byte T;
endclass
class C;
  localparam int W = 1;
endclass
typedef C1 a_t;
module m;
  localparam int W = a_t::W;
  a_t::T v;
  localparam int X = C::W;
  typedef C2 a_t;
  class C;
    localparam int W = 2;
  endclass
  if (W != 1) $error("W");
  if ($bits(v) != 32) $error("v");
  if (X != 1) $error("X");
  if (a_t::W != 2 || C::W != 2) $error("below");
endmodule
