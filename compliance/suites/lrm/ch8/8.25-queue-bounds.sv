// lrm: 8.25 6.22.1
// expect: pass
class box #(type T);
  T data;
endclass
module top;
  typedef int bounded_t[$:3];
  typedef int open_t[$];
  box #(bounded_t) a;
  box #(open_t) b;
  if (type(a) != type(b)) $error("matching type arguments");
endmodule
