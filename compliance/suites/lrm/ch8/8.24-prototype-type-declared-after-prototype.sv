// lrm: 8.24
// expect: error
// kind: semantic
// error-line: 14
// The prototype sees only the class types declared above it, so its arg_t is
// the outer one; the out-of-block declaration sees the class's arg_t. The two
// arg_t name different declarations, which is an error.
typedef logic [3:0] arg_t;
class Q;
  extern function void put(arg_t v);
  typedef bit [7:0] arg_t;
endclass

function void Q::put(arg_t v);
endfunction

module m;
endmodule
