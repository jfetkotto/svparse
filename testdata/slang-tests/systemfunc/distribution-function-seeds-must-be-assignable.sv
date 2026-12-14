
module m;
    int seed, j;
    initial begin
        j = $random(5);
        j = $random(seed + 1);
        j = $dist_uniform(5, 1, 2);
    end
endmodule
