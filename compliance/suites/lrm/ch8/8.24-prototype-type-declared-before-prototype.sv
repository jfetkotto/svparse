// lrm: 8.24
// expect: pass
// A class type declared above the prototype is the one both the prototype and
// the out-of-block declaration name.
typedef logic [3:0] arg_t;
class Q;
  typedef bit [7:0] arg_t;
  extern function int put(arg_t v);
endclass

function int Q::put(arg_t v);
  return $bits(v);
endfunction

module m;
  Q q;
  initial begin
    q = new;
    void'(q.put(1));
  end
endmodule
