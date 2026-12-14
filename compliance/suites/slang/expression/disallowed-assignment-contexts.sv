
module m;
    int i;
    int j;
    int p;
    logic [(j = 2) : 0] asdf;
    assign i = 1 + (j = 1);

    initial p = {j = 1};
    initial if (p = 1) begin end

    assign i = i++;
    assign i = ++i;

    // This is ok
    initial p = 1 + (j = 1);

    function func(int k);
    endfunction

    // Initialization in a procedural context is also ok
    initial begin
        automatic int k = 1;
        automatic int l = k++;
        static int m = 2;
        static int n = m++;

        static int foo = k; // disallowed

        func.k = 4; // ok, param is static
    end

    final begin
        p <= 5;
    end
endmodule
