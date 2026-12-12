// lrm: 22.8
// expect: pass
`default_nettype none
module a; wire w; endmodule
`default_nettype wire
module b; assign x = 1; endmodule
`default_nettype tri
`default_nettype wand
`default_nettype uwire
