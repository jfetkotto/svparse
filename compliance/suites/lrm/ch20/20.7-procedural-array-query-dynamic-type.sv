// lrm: 20.7 20.7.1
// expect: pass
module m;
  logic [7:0] data[];
  initial begin
    // The suite checks acceptance. The assertions require simulation.
    assert ($dimensions(data) == 2);
    assert ($unpacked_dimensions(data) == 1);
    assert ($size(data, 2) == 8);
    assert ($left(data, 2) == 7);
  end
endmodule
