
class Packet;
	bit [3:0] command;
	integer status;

	function integer current_status();
		current_status = status;
	endfunction

	int incr = 0;

	function integer set_status(output integer s);
		s = status;
		return s;
	endfunction

	function integer update_status();
		update_status = status;
		if (incr < 2) begin
			incr = incr + 1;
			update_status;
			void'(update_status);
			void'(set_status(update_status));
		end

		if (update_status == 0)
			if (this.update_status != 0)
				command[update_status] = 1'b0;
		return update_status;
	endfunction
endclass
