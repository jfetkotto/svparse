
module m;
    localparam int arr[3] = '{1, 2, 3};
    int j, k;
    wire integer w1 = arr.sum() with (item * 2);
    wire integer w2;
    assign w2 = arr.sum(x) with (x * 2);
    int s = arr.sum() with (item);

    initial begin
        j <= #(arr.sum() with (item)) 1;
        foreach (arr[i]) k <= @(i) 1;
    end
endmodule
