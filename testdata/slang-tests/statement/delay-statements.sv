
module m;

    int i;
    logic foo [3];

    initial begin
        #3 i++;
        #(2.1 + real'(i)) i++;

        // Invalid
        #foo i++;
    end

    wire #1step j = 1;

endmodule
