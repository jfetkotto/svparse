
interface channel_if #(
  parameter BASE_WIDTH = 4,
  parameter WIDTH = BASE_WIDTH
)(input [WIDTH-1:0] value);
endinterface

interface channel2_if #(
  parameter int BASE_WIDTH = 4,
  parameter int WIDTH = BASE_WIDTH
)(input [WIDTH-1:0] value);
endinterface

interface channel3_if #(type T = logic [3:0], type U = T)(input U value);
endinterface

interface parent_if;
  wire [3:0] value;
  channel_if child(value);
  channel2_if child2(value);
  channel3_if child3(value);
endinterface

function automatic void connect(virtual parent_if parent);
  virtual channel_if child = parent.child;
  virtual channel2_if child2 = parent.child2;
  virtual channel3_if child3 = parent.child3;
endfunction
