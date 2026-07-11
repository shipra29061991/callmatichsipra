
export function getYearsAndMonthsDiff(date1: string|undefined, date2: string|undefined) {
    
    if(date1!=undefined&&date2!=undefined){
        let start = new Date(date1);
        let end = new Date(date2);

        // Ensure start <= end
        if (start > end) {
            [start, end] = [end, start];
        }

        // Check if less than one full month
        const oneMonthLater = new Date(start);
        oneMonthLater.setMonth(oneMonthLater.getMonth() + 1);

        if (end < oneMonthLater) {
            return {years: 0, months: 0};
        }

        let years = end.getFullYear() - start.getFullYear();
        let months = end.getMonth() - start.getMonth();

        // Adjust if end day is before start day
        if (end.getDate() < start.getDate()) {
            months--;
        }

        // Normalize months
        if (months < 0) {
            years--;
            months += 12;
        }

        return { years, months };
    }
    
}
