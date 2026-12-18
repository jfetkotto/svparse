
`timescale 1ns `resetall / 1ps
`default_nettype `celldefine wire
`define UNIT 1ns
`timescale `UNIT / 1ps
`timescale 1ns/1ps `resetall
`default_nettype wire `celldefine
`endcelldefine `resetall
`define A
`ifdef A `resetall `endif
`ifndef A `resetall `else `celldefine `endif
`undef A `undefineall
`begin_keywords "1800-2017" `end_keywords
