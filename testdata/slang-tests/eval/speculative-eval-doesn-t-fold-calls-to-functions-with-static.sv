
module m(input logic clk, output logic q, output logic r, output logic s);
  function automatic int next_slot();
    static int slot = 5;
    slot = slot + 1;
    return slot;
  endfunction

  function automatic logic [3:0] next_slot4();
    static logic [3:0] slot = 4'd0;
    slot = slot + 1;
    return slot;
  endfunction

  function automatic int no_init();
    static int count;
    count++;
    return count;
  endfunction

  function automatic int wrapped();
    return next_slot();
  endfunction

  logic [15:0] pattern = 16'hB278;
  always_ff @(posedge clk) begin
    q <= pattern[next_slot()];
    r <= pattern[next_slot4()] && next_slot() != 0;
    s <= pattern[wrapped() +: 2] == 2'b0 && no_init() == 1;
  end
endmodule
