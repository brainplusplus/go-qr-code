ini contoh penggunaan saya waktu pake library endroid/qr-code

use Endroid\QrCode\Builder\Builder;
use Endroid\QrCode\Encoding\Encoding;
use Endroid\QrCode\ErrorCorrectionLevel;
use Endroid\QrCode\Label\Font\NotoSans;
use Endroid\QrCode\Label\Font\OpenSans;
use Endroid\QrCode\Label\LabelAlignment;
use Endroid\QrCode\RoundBlockSizeMode;
use Endroid\QrCode\Writer\PngWriter;

$filename = $barcode->downloaded_filename;
        $companyId = $barcode->company_id;
        $qrcode = $barcode->qrcode_authentic;
        $batch_name = $barcode->batch_name;
        $urlQrCode = "https://link.ottentiq.com/nutrima/".$qrcode;
//        $urlQrCode = "https://link.ottentiq.com/nutrima?qrcode=".$qrcode;
//        $urlQrCode = "https://cek.nutrima.id/?qrcode=".$qrcode;
        $result = Builder::create()
            ->writer(new PngWriter())
            ->writerOptions([])
            ->data($urlQrCode)
            ->encoding(new Encoding('UTF-8'))
            ->errorCorrectionLevel(ErrorCorrectionLevel::High)
            ->size(500)
            ->margin(10)
            ->roundBlockSizeMode(RoundBlockSizeMode::Margin)
//            ->logoPath(__DIR__.'/assets/symfony.png')
//            ->logoResizeToWidth(50)
//            ->logoPunchoutBackground(true)
            ->labelText($qrcode)
            ->labelFont(new NotoSans(36))
            ->labelAlignment(LabelAlignment::Center)
            ->validateResult(false)
            ->build();
        $result->saveToFile(public_path().'/'.$companyId.'/'.$batch_name.'/'.$filename);