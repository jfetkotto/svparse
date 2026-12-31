// lrm: 20.7.1
// expect: pass
module m;
  int data[3][][5];
  initial begin
    data[2] = new[4];
    assert ($size(data, 1) == 3);
    assert ($size(data[2], 1) == 4);
    assert ($size(data, 3) == 5);
    assert ($dimensions(data) == 4);
    assert ($unpacked_dimensions(data) == 3);
  end
endmodule
