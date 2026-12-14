
module m;
    specify
        $width(edge[0 1, 22, , 11] clr);
        (a += b) = 1;
        (a += > b) = 2;
        (a b) = 2;
        (posedge a => b) = 2;
        (a, b => b, c) = 2;
        (a => b) = (1, 2, 3, 4);
        ifnone (a => (b : 1)) = 2;
        $width(edge[01, 10, 0x, 1x, x0, x1, z0, 1Z] clr);
        $width(posedge [01, 10, 0x] clr);
    endspecify
endmodule
