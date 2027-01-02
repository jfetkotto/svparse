// lrm: 8.18 8.23
// expect: error
// kind: semantic
// error-line: 8
class B; protected typedef int vec; endclass
class C extends B; endclass
class D #(type T=C);
  typedef T::vec V;
endclass
module top; D#()::V v; endmodule
