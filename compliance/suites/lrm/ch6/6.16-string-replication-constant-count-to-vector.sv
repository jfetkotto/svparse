// lrm: 6.16 11.2.1 11.4.12.2
// expect: pass
// A constant multiplier leaves the literals a vector, however it is given.
package pk;
  parameter int N = 2;
endpackage
class C #(int p = 1);
  localparam int L = p;
endclass
module m (input int p);
  typedef enum { A, B } e_t;
  function automatic int f(int a);
    return a;
  endfunction
  bit [15:0] r;
  for (genvar g = 1; g < 3; g++) begin : l
    bit [15:0] q;
    initial q = {g{"H"}};
  end
  initial begin
    r = {pk::N{"H"}};
    r = {C#(2)::L{"H"}};
    r = {B{"Hi"}};
    r = {f(2){"H"}};
    r = {($bits(p) / 16){"H"}};
  end
endmodule
