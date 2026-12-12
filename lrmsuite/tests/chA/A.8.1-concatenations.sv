// lrm: A.8.1
// expect: pass
// Concatenations, replications, streaming concatenations and empty queues.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    a = {b, c}; a = {2{b}}; a = {>> {b}}; a = {<< 8 {b}};
    {a, b} = {<< byte {c, d}};
  end
endmodule
