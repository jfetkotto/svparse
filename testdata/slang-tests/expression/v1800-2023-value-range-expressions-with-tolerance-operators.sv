
module m;
    localparam a = 5.3 inside { "ASDF", 5.0, [4.0+/-2] };
    localparam b = 5.3 inside { "ASDF", 5.0, [7.0+%-25] };
    localparam c = 5 inside { [7+%-25] };
    localparam d = -6 inside { [-7+%-25] };
    localparam e = 3 inside { [7 +/- 3.6] };
    localparam f = 4 inside { [7 +/- 3.6] };
    localparam g = 11 inside { [7 +/- 3.6] };
    localparam h = 10 inside { [7 +/- 3.6] };
endmodule
