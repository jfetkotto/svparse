
module m;
    function automatic int test;
        int a = 1;
        // Randomize the function's return value along with a local variable
        void'(std::randomize(test, a) with {
            test inside {[0:100]};
            a inside {[0:50]};
        });
        return test;
    endfunction
endmodule
