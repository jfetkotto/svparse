
module m;
    int foo[];
    initial begin
        byte a, b, x;
        randcase
            a + b : x = 1;
            a - b : x = 2;
            a ^ ~b : x = 3;
            12'h800 : x = 4;
            foo : x = 5;
        endcase
    end
endmodule
