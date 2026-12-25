// lrm: 8.25 8.23
// expect: pass
// A class may name other specializations of itself: as a handle, by a typedef
// of itself, and for a member that does not lead back to the one it defines.
module m;
  class C #(int i = 0, type T = int);
    typedef C#(i, T) this_type;
    typedef logic [i : 0] V;
    typedef struct { T head; C#(7, byte)::V tail; } S;
    typedef C#(3, byte)::V A;
    C#(1) other;
    static this_type me;
  endclass
  class W #(type T = int);
    typedef T X;
  endclass
  // A default that the reference replaces is not needed.
  class P #(int a = 1, int b = $bits(P#(a, 4)::A));
    typedef logic [b - 1 : 0] A;
  endclass

  C#(2)::A a;
  C#(2)::S s;
  C#(2)::this_type h;
  P#(2)::A p;
  W#(W#(W#(byte)::X)::X)::X x;
  C#(1) o;
  initial begin
    h = new;
    o = new;
    h.other = o;
  end
  if ($bits(C#(2)::A) != 4) $error("A is the V of C#(3)");
  if ($bits(C#(2)::S) != 40) $error("S has an int and 8 bits");
  if ($bits(P#(2)::A) != 4) $error("b is 4 inside P#(a, 4)");
  if ($bits(W#(W#(W#(byte)::X)::X)::X) != 8) $error("X is byte");
  if ($bits(a) + $bits(s) + $bits(p) + $bits(x) != 56) $error("sizes");
endmodule
