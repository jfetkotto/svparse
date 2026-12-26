// lrm: 6.18 25.9
// expect: error
// kind: semantic
// error-line: 12
// The size of A is that of the q of its own virtual interface, which has the
// type A.
typedef class loop;
interface bus #(int W = 1);
  loop #(W)::A q;
endinterface
class loop #(int W = 1);
  virtual bus #(W) v;  typedef logic [$bits(v.q):0] A;
endclass
module top;
  loop #(3)::A x;
endmodule
