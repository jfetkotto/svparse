
module m;
    int segment_size[2];
    int traffic_type[2];

    function automatic void test;
        int idx = 1;

        // Randomize with element select and dist constraint
        void'(std::randomize(traffic_type[idx]) with {
            traffic_type[idx] dist {
                0 :/ 1,
                1 :/ 10,
                2 :/ 2
            };
        });

        // Randomize with element select and inside constraint
        void'(std::randomize(segment_size[0]) with {
            segment_size[0] inside {[10:10000]};
        });

        // Randomize with element select, variable index
        void'(std::randomize(segment_size[idx]) with {
            segment_size[idx] inside {[1:100]};
        });
    endfunction
endmodule
