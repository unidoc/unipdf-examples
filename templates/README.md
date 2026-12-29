# Templates

The creator package allows generating PDF files using templates. The templates
use an XML based markup language and they are parsed and translated into
creator components at runtime by the internal template processor.

The aim of templates is to make creating complex layouts a lot easier, faster,
and by writing less code. If no new data is required, template files can be
modified without the need to rebuild the application.

## Documentation

Full documentation can be found in the [documentation](documentation) directory.
The documentation is written entirely using templates so the source code can also serve as a
starting point for creating technical documents/tutorials.

Documentation PDF file: [unipdf-templates-documentation.pdf](documentation/unipdf-templates-documentation.pdf).

## Examples

- [Sample Security Report](security-report): showcases the usage of creator templates by creating a sample security report.
- [Sample Airplane Ticket](airplane-ticket): showcases the usage of creator templates by creating a sample airplane ticket.
- [Sample Aviation Checklist](aviation-checklist): showcases the usage of creator templates by creating a sample aviation checklist.
- [Sample Bank Account Statement](bank-account-statement): showcases the usage of creator templates by creating a sample bank account statement.
- [Sample Boarding Pass Document](boarding-pass): showcases the usage of creator templates by creating a sample boarding pass document.
- [Sample Trade Confirmation Document](trade-confirmation): showcases the usage of creator templates by creating a sample trade confirmation document.
- [Sample Receipt Document](receipt): showcases the usage of creator templates by creating a receipt document.
- [Sample Concert Ticket](concert-ticket): showcases the usage of creator templates by creating a sample concert ticket.
- [Sample Lab Results](lab-results): showcases the usage of creator templates by creating a sample lab results document.
- [Sample Medical Bill Document](medical-bill): showcases the usage of creator templates by creating a sample medical bill document.
- [Sample Rental Agreement](rental-agreement): showcases the usage of creator templates by creating a sample rental agreement.
- [Sample Medication Schedule Document](medication-schedule-report): showcases the usage of creator templates by creating a sample medication schedule document.
- [Sample log book document](log-book-report): showcases the usage of creator templates by creating a sample
log book document.
- [Sample Warehouse Shipment Report](warehouse-shipment-report): showcases the usage of creator templates by creating a sample warehouse shipment report.
- [Parse Once, Validate and Render Many Times](parse-validate-render): parses a template once in strict mode, validates it against each record and renders the valid ones into blocks with `Block.RenderTemplate`.
- [Document Settings, Contents, Header and Footer](document-header-footer): sets page size, margins, title, table of contents, header and footer from the template with the `<document>`, `<toc>`, `<header>` and `<footer>` tags.
- [SVG, Grids and Shapes](svg-grid-shapes): draws `<svg>`, `<grid>` and shape tags with fonts, images and subtemplates read from an `embed.FS`, and a placeholder for a missing image.
