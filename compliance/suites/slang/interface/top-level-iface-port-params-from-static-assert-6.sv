
interface my_if #(parameter type DT = logic);
    DT data;
endinterface
module test_module(my_if my_if);
    $static_assert(type(my_if.DT) == type(missing_t));
endmodule
