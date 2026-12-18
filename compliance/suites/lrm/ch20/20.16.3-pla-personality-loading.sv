// lrm: 20.16.3 20.16
// expect: pass
// The personality of a PLA is a memory, loaded with $readmemb or assigned.
module m;
  reg [1:3] mem [1:4];
  reg [1:3] a;
  reg [1:4] b;
  initial begin
    $readmemb("pla.dat", mem);
    $async$and$array(mem, a, b);
  end
endmodule
