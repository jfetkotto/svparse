// lrm: A.2.1 A.2.1.1 A.2.1.2 A.2.1.3
// expect: pass
module m #(parameter int a = 1, b = 2, parameter type t = int, localparam c = 3)
  (input wire [3:0] i1, output var logic o1, inout tri io1, input a2);
  parameter p1 = 1, p2 = 2;
  localparam lp = 1;
  specparam sp = 1;
  typedef logic ti1;
  typedef enum {X, Y} e1;
  typedef struct { int a; } s1;
  typedef union { int a; } u1;
  typedef class cc;
  typedef interface class ic;
  class cc; endclass
  interface class ic; endclass
  typedef struct packed { logic a; } sp1;
  typedef ti1 arr_t [3];
  nettype real nt;
  nettype ti1 nt2 with fn;
  function ti1 fn(input ti1 driver []); return driver[0]; endfunction
endmodule
