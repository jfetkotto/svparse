// lrm: 25.9 6.20.3 8.9
// expect: pass
//
// A type parameter the virtual interface is given no value for has its default,
// which may name another parameter. "static virtual" declares a static property.
interface bus #(int n = 9, type T = logic [n:0]);
  T v;
endinterface
class C;
  static virtual bus #(2) h;
  static virtual bus d;
  static function int f();
    return $bits(h.v) + 100 * $bits(d.v);
  endfunction
endclass
module top;
  if (C::f() != 1003) $error("f");
endmodule
