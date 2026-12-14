
module m;
    bit x, y;
    covergroup cg;
        a: coverpoint x;
        b: coverpoint y;
        c: cross a, b;
    endgroup

    localparam int g = $bits(type(cg::type_option));
    localparam int p = $bits(type(cg::a::type_option));
    localparam int c = $bits(type(cg::c::type_option));
endmodule
