// lrm: A.1.1
// expect: pass
// A library map file holds library, include and config declarations; in
// SystemVerilog source the config is the part that can appear.
module top; endmodule
config cfg; design top; endconfig
