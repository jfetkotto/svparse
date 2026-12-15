
module foo;
    always_comb
        for(int p = 0; p < 4; p++) begin
            automatic int bar;
            break;
        end

    always_comb
        for(int p = 0; p < 4; p++) begin
            begin
                automatic int bar;
                break;
            end
        end
endmodule
