
module m;
    int a;
    assign a = 1;

    always_comb std::randomize(a);

    int arr[int];
    always_comb arr.first(a);
endmodule
