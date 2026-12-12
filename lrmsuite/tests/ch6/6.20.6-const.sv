// lrm: 6.20.6
// expect: pass
module m;
  const int C = 5;
  const logic [3:0] D = 4'hA;
  int i;
  initial begin
    const int local_c = 3;
    i = C + local_c;
  end
endmodule
