
timeunit 100ps / 10fs;
module a_dat;
    timeunit 1ms / 1us;
    localparam int RU = $timeunit($root);
    localparam int RP = $timeprecision($root);
    localparam int UU = $timeunit($unit);
    localparam int UP = $timeprecision($unit);
    localparam int AU = $timeunit;
    localparam int AP = $timeprecision;
    localparam int CU = $timeunit(b_dat.c1);
    localparam int CP = $timeprecision(b_dat.c1);
endmodule

`timescale 10 fs / 1 fs
module b_dat;
    c_dat c1 ();
endmodule

`timescale 1 ns / 1 ns
module c_dat;
endmodule
