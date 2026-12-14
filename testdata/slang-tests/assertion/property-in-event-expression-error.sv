
module m;
    property p; 1; endproperty
    initial begin
        @(p);
    end
endmodule
