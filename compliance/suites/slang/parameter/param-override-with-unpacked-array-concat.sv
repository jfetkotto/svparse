
module m #(parameter int arr[3] = '{0, 0, 0});
    localparam int total = arr[0] + arr[1] + arr[2];
endmodule
