
module m;
    int a, b;
    initial begin
        b = randomize(a) with {
            a dist { 1 :/ 1, [2:9] :/ 9};
            a inside {[1:9]};
        };
    end
endmodule
