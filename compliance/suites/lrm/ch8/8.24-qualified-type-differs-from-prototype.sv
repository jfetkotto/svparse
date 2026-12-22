// lrm: 8.24
// expect: error
// kind: semantic
// error-line: 14
// The prototype's arg_t is the outer one, declared before it; the out-of-block
// declaration names the class's arg_t through the class qualifier. They are
// different declarations.
typedef logic [3:0] arg_t;
class Q;
  extern function void put(arg_t v);
  typedef bit [7:0] arg_t;
endclass

function void Q::put(Q::arg_t v);
endfunction

module m;
endmodule
