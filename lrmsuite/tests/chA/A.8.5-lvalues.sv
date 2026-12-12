// lrm: A.8.5
// expect: pass
// Assignment targets may be selected, concatenated or streamed.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    arr[0] = 1; v[3:0] = 4'h1; v[2 +: 2] = 2'b1;
    {a, b} = 64'd1;
    {>> {a, b}} = 64'd1;
  end
endmodule
