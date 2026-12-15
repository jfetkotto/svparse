
module m;
    event e;
    event arr[3];
    initial begin
        -> e;
        ->> #3 e;
        -> arr[1];
    end
endmodule
