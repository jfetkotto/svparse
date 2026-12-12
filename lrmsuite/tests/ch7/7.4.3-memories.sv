// lrm: 7.4.3
// expect: pass
// A memory is an unpacked array of vectors; one word is read or written at a
// time.
module m;
  logic [7:0] mem [0:255];
  logic [7:0] w;
  initial begin
    mem[0] = 8'hAA;
    w = mem[10];
    mem[3][2] = 1'b1;
    w = mem[1][7:4];
  end
endmodule
