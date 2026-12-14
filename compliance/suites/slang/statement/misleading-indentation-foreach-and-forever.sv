
module m;
    int x;
    int arr[] = {};
    initial begin
        foreach (arr[i])
            x = 1;
            x = 2;

        forever
            x = 1; x = 2;
    end
endmodule
