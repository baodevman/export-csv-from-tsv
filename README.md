# Export CSV from TSV

This repository contains a Go script designed to fetch a Tab-Separated Values (TSV) file from an Amazon S3 pre-signed URL and convert it to a Comma-Separated Values (CSV) file. The script is useful for users who need to process TSV data from S3 and convert it into a CSV format compatible with tools like Excel or other data processing applications.

## Problem

When working with data hosted on Amazon S3, you may encounter files accessible via pre-signed URLs, which are temporary links to private S3 objects. In this case, the file is a TSV file, where fields are separated by tabs (`\t`) rather than commas, as in a CSV file. However, many tools and workflows prefer or require CSV format for easier data manipulation. 

The challenges include:
- **TSV Format**: The file uses tabs as delimiters, which is not directly compatible with CSV-based tools without conversion.
- **Pre-Signed URL**: The S3 URL has a limited validity period (e.g., 5 minutes), requiring programmatic access to fetch the file before it expires.
- **Manual Conversion**: Browsers or simple "Save As" actions cannot automatically convert TSV to CSV, and renaming a TSV file to `.csv` does not produce a valid CSV file.
- **Data Accessibility**: The data may contain special characters (e.g., `�` in `tarte tartelette� Spark...`) or complex structures, requiring robust handling.

## Solution

The Go script (`main.go`) in this repository addresses these issues by:
1. **Fetching the TSV File**: Uses an HTTP request to download the TSV file from the provided S3 pre-signed URL.
2. **Parsing TSV Data**: Reads the TSV file line by line, splitting each line by tabs to extract fields.
3. **Converting to CSV**: Writes the parsed data to a CSV file, using commas as delimiters, making it compatible with standard CSV tools.
4. **Error Handling**: Includes checks for common issues like failed HTTP requests, file creation errors, or invalid data formats.

The script is lightweight, uses only Go's standard library, and is easy to modify for specific TSV structures or additional data processing needs.

## Features
- **Automated Conversion**: Converts TSV to CSV without manual intervention.
- **S3 Integration**: Handles pre-signed S3 URLs for secure, temporary access to files.
- **Robust Error Handling**: Gracefully handles HTTP errors, file I/O issues, and data parsing problems.
- **Customizable**: Easily adaptable to different TSV structures by modifying the field parsing logic.

## Prerequisites
- **Go**: Install Go (version 1.16 or later recommended) from [golang.org](https://golang.org/dl/).
- A valid Amazon S3 pre-signed URL pointing to a TSV file.
- Basic knowledge of running Go programs via the command line.

## Installation
1. Clone this repository:
   ```bash
   git clone git@github.com:baodevman/export-csv-from-tsv.git
   cd export-csv-from-tsv
   ```
2. Ensure Go is installed:
   ```bash
   go version
   ```

## Usage
**Run the Script**:
   ```bash
   go run main.go -url="<your-s3-pre-signed-url>"
   ```

3. **Output**: The script generates a file named `output.csv` in the same directory, containing the TSV data converted to CSV format.

## Example Data
The script expects a TSV file with a structure similar to the following (example from an Amazon product listing dataset):
```
item-name	item-description	listing-id	seller-sku	price	quantity	open-date	image-url	item-is-marketplace	product-id-type	zshop-shipping-fee	item-note	item-condition	zshop-category1	zshop-browse-path	zshop-storefront-feature	asin1	asin2	asin3	will-ship-internationally	expedited-shipping	zshop-boldface	product-id	bid-for-featured-placement	add-delete	pending-quantity	fulfillment-channel	merchant-shipping-group	status
Product ABC		011223344	AB-BC01-A1BC	59.48	18	2024-05-04 01:10:37 PDT		y	1			11				B0A1AA1BC2						B0A1AA1BC2			0	DEFAULT	Migrated Template	Inactive
```

The output CSV will have the same fields, but with commas as delimiters, suitable for opening in Excel or other CSV-compatible tools.

## Notes
- **URL Expiry**: If the S3 pre-signed URL expires, you’ll need a new one.
- **Customization**: If your TSV has a different structure, modify the script’s parsing logic (e.g., adjust the `strings.Split` call or add data validation).
- **Dependencies**: The script uses only Go’s standard library

## Troubleshooting
- **Error: "received status code 403"**: The S3 URL has likely expired or is invalid. Obtain a new pre-signed URL.
- **CSV Formatting Issues**: If the output CSV has misaligned fields, check for tabs or special characters in the TSV data. Add preprocessing to handle these cases.

## Contributing
Feel free to submit issues or pull requests to improve the script, such as adding support for custom delimiters, data cleaning, or additional output formats.

## License
This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## Contact
For questions or support, open an issue on this repository or contact [baodevman] on GitHub.