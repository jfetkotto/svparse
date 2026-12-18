
module m;
    initial begin
        bit b;
        b = $isunbounded();
        b = $isunbounded(1, 2);
    end
endmodule
