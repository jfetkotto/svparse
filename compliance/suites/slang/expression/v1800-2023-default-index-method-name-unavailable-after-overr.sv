
module top;
    int arr[] = '{1, 2, 3};
    int qi[$];
    initial begin
        qi = arr.find(item, iter_index) with (item.index != 0);
        qi = arr.find(item, iter_index) with (item.index() != 0);
        qi = arr.find(item, iter_index) with (item.iter_index != 0);
        qi = arr.find(item) with (item.index != 0);
    end
endmodule
