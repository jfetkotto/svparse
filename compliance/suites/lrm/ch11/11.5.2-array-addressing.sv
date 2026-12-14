// lrm: 11.5.2
// expect: pass
module m;
  logic [7:0] mem [0:15];
  logic [7:0] two [4][4];
  logic [3:0][7:0] pk [2];
  logic r;
  initial begin
    mem[3] = 8'h1;
    r = mem[3][0];
    r = mem[3][7:4];
    two[1][2] = 8'h2;
    r = two[1][2][3];
    pk[1][2][3] = 1;
    pk[1][2] = 8'h5;
  end
endmodule
