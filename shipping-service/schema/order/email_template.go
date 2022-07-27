package order

var (
	warehouseReceivedEmail = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 400;
        src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvl4jLazX3dA.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 400;
        src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvk4jLazX3dGTP.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 500;
        src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveRhf6Xl7Glw.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 500;
        src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveQhf6Xl7Gl3LX.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 700;
        src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eRhf6Xl7Glw.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 700;
        src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eQhf6Xl7Gl3LX.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 800;
        src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eRhf6Xl7Glw.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 800;
        src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eQhf6Xl7Gl3LX.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type="text/css">
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body class="pc-fb-font" bgcolor="#f4f4f4" style="background-color: #f4f4f4; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; width: 100%% !important; Margin: 0 !important; padding: 0; line-height: 1.5; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%" border="0" cellpadding="0" cellspacing="0">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- START MODULE: Header 2 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-header-box-s3" background="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-received/hwhite1x-xbp.png" style="vertical-align: top; background-color: #ffffff; background-image: url('https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-received/hwhite1x-xbp.png'); background-position: top center; background-size: cover; width: 600px; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" width="600" valign="top" bgcolor="#ffffff">
                          <!--[if gte mso 9]>
            <v:rect xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false" style="width:600px;height:784px">
                <v:fill type="frame" src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-received/hwhite1x-xbp.png" color="#1B1B1B"></v:fill>
                <v:textbox inset="40px,34px,40px,55px">
                    <div>
            <![endif]-->
                          <div class="pc-header-box-in" style="padding: 34px 40px 55px;">
                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                              <tbody>
                                <tr>
                                  <td align="center" style="vertical-align: top;" valign="top">
                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 130px;" width="130">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top;" valign="top"> <a href="https://www.hypremium.com/" style="text-decoration: none;">
                                            <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-received/hypremium2x-qrv.png" width="130" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; Margin: 0 auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 700; color: #ffffff;">
                                        </a> </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top;" valign="top">
                                    <table class="pc-spacing pc-m-header-2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; height: 61px; line-height: 61px; font-size: 61px;" valign="top">&nbsp;</td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top;" valign="top">
                                    <table class="pc-header-cta-s2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-header-cta-title pc-fb-font;color:yes" style="vertical-align: top; padding: 12px 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #000000" valign="top" align="center">Your order has been received by our warehouse for verification</td>
                                                </tr>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 30px 0 0 0; text-align: center;" valign="top" align="center"> <img src="%v" width="285" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; color: #ffffff; max-width: 100%%; height: auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; Margin: 0 auto;"> </td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-header-cta-text pc-fb-font" style="vertical-align: top; padding: 30px 0 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; letter-spacing: -0.2px; color: #4a4a4a" valign="top" align="center">The %v you ordered has been received by our facility for verification. You will receive notice when the product has been reviewed by our authentication specialists.<br><br><strong>ORDER #%v</strong></td>
                                                </tr>
                                                <tr>
                                                  <td style="vertical-align: top;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td style="vertical-align: top; height: 24px; line-height: 24px; font-size: 24px;" valign="top">&nbsp;</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 5px 0;" valign="top" align="center">
                                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: auto;">
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </td>
                                </tr>
                              </tbody>
                            </table>
                          </div>
                          <!--[if gte mso 9]>
            </div>
            <p style="margin:0;mso-hide:all">
                <o:p xmlns:o="urn:schemas-microsoft-com:office:office">&nbsp;</o:p>
            </p>
            </v:textbox>
            </v:rect>
            <![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Header 2 -->
                  <!-- START MODULE: Footer 4 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-footer-box-s3" style="vertical-align: top; padding: 31px 40px 39px; background-color: #1B1B1B; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#1B1B1B">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-footer-row-s2" style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]>
                        <table width="100%%" border="0" cellspacing="0" cellpadding="0">
                            <tr>
                                <td width="260" style="width:260px;" valign="top">
                        <![endif]-->
                                  <table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="left" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td class="pc-footer-text-s2 pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"> <a style="text-decoration: none; cursor: text; color: #ffffff"></a><a style="color: #ffffff; text-decoration: none;" href="https://www.hypremium.com/">Hypremium.com</a> </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]>
                        </td>
                        <td width="260" style="width:260px;" align="right">
                        <![endif]-->
                                  <table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="right" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top" align="left"> <a style="text-decoration: none;" href="https://twitter.com/hypremium">
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-received/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
                                    </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none;" href="https://www.instagram.com/hypremium/">
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-received/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
                                    </a> </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]>
                        </td></tr></table>
                        <![endif]-->
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                          </table>
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top"> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/privacy_policy_text">Privacy Policy </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/terms_of_service_text">Terms</a> </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>

</html>`
	warehouseAcceptedEmail = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 400;
        src: local('Libre Franklin'), local('LibreFranklin-Regular'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zE.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zc.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 500;
        src: local('Libre Franklin Medium'), local('LibreFranklin-Medium'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 700;
        src: local('Libre Franklin Bold'), local('LibreFranklin-Bold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 800;
        src: local('Libre Franklin ExtraBold'), local('LibreFranklin-ExtraBold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q1s.woff2') format('woff2');
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-sm-p-25-30 {
        padding: 25px 30px !important
      }
      .pc-sm-w-100pc {
        width: 100%% !important
      }
      .pc-sm-p-30-20 {
        padding: 30px 20px !important
      }
      .pc-sm-fs-30 {
        font-size: 30px !important
      }
      .pc-sm-fs-18 {
        font-size: 18px !important
      }
      .pc-sm-p-30-10 {
        padding: 30px 10px !important
      }
      .pc-sm-fs-20 {
        font-size: 20px !important
      }
      .pc-sm-mw-100pc {
        min-width: 100%% !important
      }
      .pc-sm-p-35-30 {
        padding: 35px 30px !important
      }
      .pc-sm-p-31-30-39 {
        padding: 31px 40px 39px !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-xs-p-15-20 {
        padding: 15px 20px !important
      }
      .pc-xs-p-25-10 {
        padding: 25px 10px !important
      }
      .pc-xs-fs-16 {
        font-size: 16px !important
      }
      .pc-xs-br-disabled br {
        display: none !important
      }
      .pc-xs-p-25-0 {
        padding: 25px 0 !important
      }
      .pc-xs-p-25-20 {
        padding: 25px 20px !important
      }
      .pc-xs-p-15-20-25 {
        padding: 15px 20px 25px !important
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-content-box-s3 {
        padding: 35px 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-content-box-s3 {
        padding: 25px 20px !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type=”text/css”>
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body style="width: 100%% !important; margin: 0; padding: 0; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" marginheight="0" marginwidth="0" class="">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; background-color: #f4f4f4" width="100%%" border="0" cellpadding="0" cellspacing="0" class="pc-email-body" bgcolor="#f4f4f4">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- BEGIN MODULE: Menu 7 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-25-30 pc-xs-p-15-20" style="vertical-align: top; padding: 29px 40px; background-color: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#ffffff">
                          <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellspacing="0" cellpadding="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <span style="mso-hide: all; font-size: 1px; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;">&nbsp;</span>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="130" style="width: 130px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                            <tbody>
                              <tr>
                                <td align="center" style="vertical-align: top; padding: 10px 0;" valign="top">
                                  <table align="center" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top;" valign="top">
                                          <a href="http://hypremium.com" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-authentic/email-logo-black-790.png" width="130" height="22" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 500; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td align="right" style="vertical-align: top; padding: 13px 0 10px;" valign="top">
                                  <table class="pc-sm-w-100pc" align="right" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 10px; line-height: 1.3; text-align: center; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" valign="top" align="center">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-authentic/twitter-dark.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-authentic/instagram-dark.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Menu 7 -->
                  <!-- BEGIN MODULE: Transactional 7 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-30-10 pc-xs-p-25-0" style="vertical-align: top; padding: 40px 20px; background: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top">
                          <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="line-height: 1.429; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; color: #4a4a4a; vertical-align: top; padding: 0 20px" valign="top">
                                  Order #%v
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-30 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #000000; padding: 0 20px; vertical-align: top" valign="top">Hello, </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-18 pc-xs-fs-16 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1.5; letter-spacing: -0.2px; color: #9B9B9B; padding: 0 20px; vertical-align: top;" valign="top">Your order is on the way to you. <br>Track your shipment to see the delivery status.</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; padding: 0 10px;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 5px 10px;" valign="top">
                                          <table border="0" cellpadding="0" cellspacing="0" role="presentation">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top; border-radius: 8px; padding: 14px 19px; background-color: #000000; text-align: center" valign="top" bgcolor="#000000" align="center">
                                                  <a class="pc-fb-font" href="http://wwwapps.ups.com/WebTracking/track?track=yes&trackNums=%v" style="text-decoration: none; word-break: break-word; line-height: 1.5; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: 500; color: #ffffff;">TRACKING </a>
                                                </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-size: 0;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Order Number</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top"><strong>#%v</strong></td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Order Date</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 10px; line-height: 0; font-size: 0;" height="10" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-size: 0;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Shipping Address</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v<br>%v <br>%v, %v %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">

                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; height: 20px; line-height: 0; font-size: 0;" height="20" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="padding: 0 20px; vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <th class="pc-fb-font" style="text-align: left; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 400px; color: #151515;" align="left">
                                          Item
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 44px; color: #151515;" align="right">
                                          Qty
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; padding: 10px 0; width: 56px; color: #151515;" align="right">
                                          Price
                                        </th>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 20px 10px 20px 0; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="400"><tr><td width="120" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 120px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 0 20px 0 0;" valign="top">
                                                    <img class="pc-fb-font" src="%v" width="100" alt="" style="border: 0; outline: 0; line-height: 100%%; -ms-interpolation-mode: bicubic; display: block;" height="">
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 280px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 9px 0 0;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.3px; line-height: 1.556; font-weight: 500; font-size: 18px; color: #151515; vertical-align: top; padding: 0 0 4px 0;" valign="top">
                                                            %v
                                                          </td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.2px; line-height: 1.5; font-size: 16px; color: #9B9B9B; vertical-align: top;" valign="top"><strong>Size</strong>: %v | <strong>Condition</strong>: New<br>SKU: %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 10px 20px 0; text-align: right; color: #9B9B9B; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top" align="right">
                                          1
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 0 20px; text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; color: #151515;" valign="top" align="right">
                                          $%v
                                        </td>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td colspan="3" height="20" style="height: 20px; line-height: 0; font-size: 0;">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td colspan="3" height="20" style="height: 20px; line-height: 0; font-size: 0;">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td class="pc-fb-font pc-sm-fs-20" style="vertical-align: top; padding: 20px 10px 0 0; text-align: right; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.4px; line-height: 1.417; font-size: 24px; border-top: 2px solid #E5E5E5; font-weight: bold; color: #151515;" valign="top" align="right">
                                          Total:
                                        </td>
                                        <td class="pc-fb-font pc-sm-fs-20" style="vertical-align: top; padding: 20px 0 0; text-align: right; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.4px; line-height: 1.417; font-size: 24px; border-top: 2px solid #E5E5E5; font-weight: bold; color: #151515;" valign="top" align="right">
                                          $%v
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Transactional 7 -->
                  <!-- BEGIN MODULE: Content 16 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-content-box-s3" style="vertical-align: top; padding: 40px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: middle;" valign="middle">
                                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 30px;" width="30">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-authentic/app-icon-with-white-glow--cku.png" alt="" style="border: 0; text-decoration: none; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; width: 30px;" width="30" height="30"> </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: middle; padding-left: 10px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #ffffff" valign="middle">Help Center</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.56; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; letter-spacing: -0.2px; color: #ffffff" valign="top">Please feel free to contact us if you have any questions or concerns at support@hypremium.com<br><br>If you didn’t make this change or if you believe an unauthorized person has accessed your account, go to support@hypremium.com to reset your password immediately.<br><br>Hypremium Support</td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Content 16 -->
                  <!-- BEGIN MODULE: Footer 4 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-31-30-39 pc-xs-p-15-20-25" style="vertical-align: top; padding: 31px 40px 39px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="260" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td class="pc-xs-br-disabled pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"><strong>Hypremium.com</strong></td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="260" align="right" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" border="0" cellpadding="0" cellspacing="0" align="right" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td align="left" style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-authentic/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-authentic/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td height="10" style="height: 10px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top">
                                  <a href="https://api.hypremium.com/static/static/contracts/privacy_policy_text" style="text-decoration: none; color: #ffffff">Privacy Policy</a>
                                  <span>&nbsp;&nbsp;</span>
                                  <a href="https://api.hypremium.com/static/static/contracts/terms_of_service_text" style="text-decoration: none; color: #ffffff">Terms</a>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>
</html>`
	warehouseRejectedEmailToBuyer = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8">
<meta http-equiv="X-UA-Compatible" content="IE=edge">
<meta name="format-detection" content="telephone=no">
<meta name="x-apple-disable-message-reformatting">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title></title>
<style type="text/css">
@media screen {
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 400;
		src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvl4jLazX3dA.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 400;
		src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvk4jLazX3dGTP.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 500;
		src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveRhf6Xl7Glw.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 500;
		src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveQhf6Xl7Gl3LX.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 700;
		src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eRhf6Xl7Glw.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 700;
		src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eQhf6Xl7Gl3LX.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 800;
		src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eRhf6Xl7Glw.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 800;
		src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eQhf6Xl7Gl3LX.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
}

#outlook a {
	padding: 0;
}

.ExternalClass,
.ReadMsgBody {
	width: 100%%;
}

.ExternalClass,
.ExternalClass p,
.ExternalClass td,
.ExternalClass div,
.ExternalClass span,
.ExternalClass font {
	line-height: 100%%;
}

div[style*="margin: 14px 0;"],
div[style*="margin: 16px 0;"] {
	margin: 0 !important;
}

@media only screen and (min-width:621px) {
	.pc-container {
		width: 620px !important;
	}
}

@media only screen and (max-width:620px) {
	.pc-footer-box-s3,
	.pc-header-box-s3 .pc-header-box-in {
		padding-left: 30px !important;
		padding-right: 30px !important
	}
	.pc-footer-row-s2 .pc-footer-row-col {
		width: 100%% !important
	}
}

@media only screen and (max-width:525px) {
	.pc-header-box-s3 .pc-header-box-in {
		padding: 25px 20px 20px !important
	}
	.pc-spacing.pc-m-header-2 td {
		font-size: 53px !important;
		height: 53px !important;
		line-height: 53px !important
	}
	.pc-header-cta-s2 .pc-header-cta-title {
		font-size: 30px !important;
		line-height: 1.42 !important
	}
	.pc-footer-text-s2 br,
	.pc-header-cta-text br,
	.pc-header-cta-title br {
		display: none !important
	}
	.pc-footer-box-s3 {
		padding: 15px 20px 25px !important
	}
}
</style>
<!--[if mso]>
<style type="text/css">
.pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
</style>
<![endif]-->
<!--[if gte mso 9]>
<xml>
<o:OfficeDocumentSettings>
	<o:AllowPNG/>
	<o:PixelsPerInch>96</o:PixelsPerInch>
</o:OfficeDocumentSettings>
</xml>
<![endif]-->
</head>
<body class="pc-fb-font" bgcolor="#f4f4f4" style="background-color: #f4f4f4; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; width: 100%% !important; Margin: 0 !important; padding: 0; line-height: 1.5; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%">
<table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%" border="0" cellpadding="0" cellspacing="0">
<tbody>
	<tr>
		<td style="padding: 0; vertical-align: top;" align="center" valign="top">
			<!--[if (gte mso 9)|(IE)]>
	<table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
	<![endif]-->
			<table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
				<tbody>
					<tr>
						<td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
									</tr>
								</tbody>
							</table>
							<!-- START MODULE: Header 2 -->
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td class="pc-header-box-s3" background="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hwhite3x-dum.png" style="vertical-align: top; background-color: #ffffff; background-image: url('https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hwhite3x-dum.png'); background-position: top center; background-size: cover; width: 600px; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" width="600" valign="top" bgcolor="#ffffff">
											<!--[if gte mso 9]>
				<v:rect xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false" style="width:600px;height:784px">
						<v:fill type="frame" src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hwhite3x-dum.png" color="#1B1B1B"></v:fill>
						<v:textbox inset="40px,34px,40px,55px">
								<div>
				<![endif]-->
											<div class="pc-header-box-in" style="padding: 34px 40px 55px;">
												<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
													<tbody>
														<tr>
															<td align="center" style="vertical-align: top;" valign="top">
																<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 130px;" width="130">
																	<tbody>
																		<tr>
																			<td style="vertical-align: top;" valign="top"> <a href="https://www.hypremium.com/" style="text-decoration: none;">
																				<img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hypremium2x-pf3.png" width="130" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; Margin: 0 auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 700; color: #ffffff;">
																		</a> </td>
																		</tr>
																	</tbody>
																</table>
															</td>
														</tr>
														<tr>
															<td style="vertical-align: top;" valign="top">
																<table class="pc-spacing pc-m-header-2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																	<tbody>
																		<tr>
																			<td style="vertical-align: top; height: 61px; line-height: 61px; font-size: 61px;" valign="top">&nbsp;</td>
																		</tr>
																	</tbody>
																</table>
															</td>
														</tr>
														<tr>
															<td style="vertical-align: top;" valign="top">
																<table class="pc-header-cta-s2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																	<tbody>
																		<tr>
																			<td style="vertical-align: top;" valign="top">
																				<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																					<tbody>
																						<tr>
																							<td class="pc-header-cta-title pc-fb-font;color:yes" style="vertical-align: top; padding: 12px 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #000000" valign="top" align="center">Your order has not <br>passed authentication.</td>
																						</tr>
																						<tr>
																							<td style="vertical-align: top; padding: 30px 0 0 0; text-align: center;" valign="top" align="center"> <img src="%v" width="285" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; color: #ffffff; max-width: 100%%; height: auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; Margin: 0 auto;"> </td>
																						</tr>
																						<tr>
																							<td class="pc-header-cta-text pc-fb-font" style="vertical-align: top; padding: 30px 0 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; letter-spacing: -0.2px; color: #4a4a4a" valign="top" align="center">The %v that you purchased has not passed the authentication process by our review team. <br><br>We're processing the item and will be shipping it back to the seller shortly. We apologize for the inconvenience, you will be fully refunded.</td>
																						</tr>
																						<tr>
																							<td style="vertical-align: top;" valign="top">
																								<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																									<tbody>
																										<tr>
																											<td style="vertical-align: top; height: 24px; line-height: 24px; font-size: 24px;" valign="top">&nbsp;</td>
																										</tr>
																									</tbody>
																								</table>
																							</td>
																						</tr>
																					</tbody>
																				</table>
																			</td>
																		</tr>
																	</tbody>
																</table>
															</td>
														</tr>
													</tbody>
												</table>
											</div>
											<!--[if gte mso 9]>
				</div>
				<p style="margin:0;mso-hide:all">
						<o:p xmlns:o="urn:schemas-microsoft-com:office:office">&nbsp;</o:p>
				</p>
				</v:textbox>
				</v:rect>
				<![endif]-->
										</td>
									</tr>
								</tbody>
							</table>
							<!-- END MODULE: Header 2 -->
							<!-- START MODULE: Footer 4 -->
							<table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
									</tr>
								</tbody>
							</table>
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td class="pc-footer-box-s3" style="vertical-align: top; padding: 31px 40px 39px; background-color: #1B1B1B; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#1B1B1B">
											<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
												<tbody>
													<tr>
														<td class="pc-footer-row-s2" style="vertical-align: top;" valign="top">
															<!--[if (gte mso 9)|(IE)]>
										<table width="100%%" border="0" cellspacing="0" cellpadding="0">
												<tr>
														<td width="260" style="width:260px;" valign="top">
										<![endif]-->
															<table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="left" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
																<tbody>
																	<tr>
																		<td class="pc-footer-text-s2 pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"> <a style="text-decoration: none; cursor: text; color: #ffffff"></a><a style="color: #ffffff; text-decoration: none;" href="https://www.hypremium.com/">Hypremium.com</a> </td>
																	</tr>
																</tbody>
															</table>
															<!--[if (gte mso 9)|(IE)]>
										</td>
										<td width="260" style="width:260px;" align="right">
										<![endif]-->
															<table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="right" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
																<tbody>
																	<tr>
																		<td style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top" align="left"> <a style="text-decoration: none;" href="https://twitter.com/hypremium">
																		<img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
																</a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none;" href="https://www.instagram.com/hypremium/">
																		<img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
																</a> </td>
																	</tr>
																</tbody>
															</table>
															<!--[if (gte mso 9)|(IE)]>
										</td></tr></table>
										<![endif]-->
														</td>
													</tr>
												</tbody>
											</table>
											<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
												<tbody>
													<tr>
														<td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
													</tr>
												</tbody>
											</table>
											<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
												<tbody>
													<tr>
														<td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top"> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/privacy_policy_text">Privacy Policy </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/terms_of_service_text">Terms</a> </td>
													</tr>
												</tbody>
											</table>
										</td>
									</tr>
								</tbody>
							</table>
							<!-- END MODULE: Footer 4 -->
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
									</tr>
								</tbody>
							</table>
						</td>
					</tr>
				</tbody>
			</table>
			<!--[if (gte mso 9)|(IE)]>
	</td></tr></table>
	<![endif]-->
		</td>
	</tr>
</tbody>
</table>
</body>

</html>`
	warehouseRejectedEmailToSeller = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 400;
        src: local('Libre Franklin'), local('LibreFranklin-Regular'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zE.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zc.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 500;
        src: local('Libre Franklin Medium'), local('LibreFranklin-Medium'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 700;
        src: local('Libre Franklin Bold'), local('LibreFranklin-Bold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 800;
        src: local('Libre Franklin ExtraBold'), local('LibreFranklin-ExtraBold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q1s.woff2') format('woff2');
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-sm-p-34-30-55 {
        padding: 34px 30px 55px !important
      }
      .pc-sm-p-25-30 {
        padding: 25px 30px !important
      }
      .pc-sm-w-100pc {
        width: 100%% !important
      }
      .pc-sm-p-30-20 {
        padding: 30px 20px !important
      }
      .pc-sm-fs-30 {
        font-size: 30px !important
      }
      .pc-sm-fs-20 {
        font-size: 20px !important
      }
      .pc-sm-fs-18 {
        font-size: 18px !important
      }
      .pc-sm-p-30-10 {
        padding: 30px 10px !important
      }
      .pc-sm-mw-100pc {
        min-width: 100%% !important
      }
      .pc-sm-p-35-30 {
        padding: 35px 30px !important
      }
      .pc-sm-p-37-30-40 {
        padding: 37px 30px 40px !important
      }
      .pc-sm-p-31-30-39 {
        padding: 31px 40px 39px !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-xs-p-25-20-20 {
        padding: 25px 20px 20px !important
      }
      .pc-xs-h-53 {
        height: 53px !important
      }
      .pc-xs-fs-30 {
        font-size: 30px !important
      }
      .pc-xs-lh-1-42 {
        line-height: 1.42 !important
      }
      .pc-xs-br-disabled br {
        display: none !important
      }
      .pc-xs-p-15-20 {
        padding: 15px 20px !important
      }
      .pc-xs-p-25-10 {
        padding: 25px 10px !important
      }
      .pc-xs-fs-16 {
        font-size: 16px !important
      }
      .pc-xs-p-25-0 {
        padding: 25px 0 !important
      }
      .pc-xs-p-25-20 {
        padding: 25px 20px !important
      }
      .pc-xs-fs-14 {
        font-size: 14px !important
      }
      .pc-xs-p-15-20-25 {
        padding: 15px 20px 25px !important
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-content-box-s3 {
        padding: 35px 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-content-box-s3 {
        padding: 25px 20px !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type=”text/css”>
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body style="width: 100%% !important; margin: 0; padding: 0; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" marginheight="0" marginwidth="0" class="">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; background-color: #f4f4f4" width="100%%" border="0" cellpadding="0" cellspacing="0" class="pc-email-body" bgcolor="#f4f4f4">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- BEGIN MODULE: Menu 7 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-25-30 pc-xs-p-15-20" style="vertical-align: top; padding: 29px 40px; background-color: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#ffffff">
                          <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellspacing="0" cellpadding="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <span style="mso-hide: all; font-size: 1px; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;">&nbsp;</span>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="130" style="width: 130px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                            <tbody>
                              <tr>
                                <td align="center" style="vertical-align: top; padding: 10px 0;" valign="top">
                                  <table align="center" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top;" valign="top">
                                          <a href="https://www.hypremium.com/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-listing-rejected-new/email-logo-black-790.png" width="130" height="22" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 500; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td align="right" style="vertical-align: top; padding: 13px 0 10px;" valign="top">
                                  <table class="pc-sm-w-100pc" align="right" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 10px; line-height: 1.3; text-align: center; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" valign="top" align="center">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-listing-rejected-new/twitter-dark.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-listing-rejected-new/instagram-dark.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Menu 7 -->
                  <!-- BEGIN MODULE: Transactional 5 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-30-10 pc-xs-p-25-0" style="vertical-align: top; padding: 40px 20px; background: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top">
                          <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="line-height: 1.429; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; color: #4a4a4a; vertical-align: top; padding: 0 20px" valign="top">
                                  Order #%v
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-30 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #151515; padding: 0 20px; vertical-align: top" valign="top">Hello, </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-18 pc-xs-fs-16 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1.5; letter-spacing: -0.2px; color: #9B9B9B; padding: 0 20px; vertical-align: top;" valign="top">We received your %v, but our specialist noticed the following issue(s): %v. At this moment we can not accept the item because it does not meet the Hypremium standard. We have shipped back the item to your return address, you can find your tracking number below.</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="padding: 0 10px; vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 5px 10px;" valign="top">
                                          <table border="0" cellpadding="0" cellspacing="0" role="presentation">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top; border-radius: 8px; padding: 14px 19px; background-color: #000000; text-align: center" valign="top" bgcolor="#000000" align="center">
                                                  <a class="pc-fb-font" href="http://wwwapps.ups.com/WebTracking/track?track=yes&trackNums=%v" style="text-decoration: none; word-break: break-word; line-height: 1.5; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: 500; color: #ffffff;">View Tracking</a>
                                                </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; font-size: 0;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #000000" valign="top">Order Number</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top"><strong>#%v</strong></td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Order Date</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v</td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 10px; line-height: 0; font-size: 0;" height="10" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; font-size: 0;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Shipping Address</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">
                                                    %v <br>%v <br>%v, %v %v
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                </td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td height="20" valign="top" style="vertical-align: top; height: 20px; line-height: 0; font-size: 0;">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; padding: 0 20px" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <th class="pc-fb-font" style="text-align: left; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 400px; color: #151515;" align="left">
                                          Item
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 44px; color: #151515;" align="right">Qty</th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; padding: 10px 0; width: 56px; color: #151515;" align="right">
                                          Price
                                        </th>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 20px 10px 20px 0; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="400"><tr><td width="120" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 120px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 0 20px 0 0;" valign="top">
                                                    <img class="pc-fb-font" src="%v" width="100" alt="" style="border: 0; outline: 0; line-height: 100%%; -ms-interpolation-mode: bicubic; display: block;" height="">
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 280px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 9px 0 0;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.3px; line-height: 1.556; font-weight: 500; font-size: 18px; color: #151515; vertical-align: top; padding: 0 0 4px 0;" valign="top">%v</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.2px; line-height: 1.5; font-size: 16px; color: #9B9B9B; vertical-align: top;" valign="top"><strong>U.S Mens Size</strong>: %v | <strong>Condition</strong>: New <br>SKU: %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 10px 20px 0; text-align: right; color: #9B9B9B; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top" align="right">
                                          1
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 0 20px; text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; color: #151515;" valign="top" align="right">$%v</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Transactional 5 -->
                  <!-- BEGIN MODULE: Content 16 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-content-box-s3" style="vertical-align: top; padding: 40px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: middle;" valign="middle">
                                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 30px;" width="30">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-listing-rejected-new/app-icon-with-white-glow--cku.png" alt="" style="border: 0; text-decoration: none; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; width: 30px;" width="30" height="30"> </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: middle; padding-left: 10px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #ffffff" valign="middle">Help Center</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Content 16 -->
                  <!-- BEGIN MODULE: Footer 4 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-31-30-39 pc-xs-p-15-20-25" style="vertical-align: top; padding: 31px 40px 39px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="260" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td class="pc-xs-br-disabled pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"><strong>Hypremium.com</strong></td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="260" align="right" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" border="0" cellpadding="0" cellspacing="0" align="right" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td align="left" style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-listing-rejected-new/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-listing-rejected-new/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td height="10" style="height: 10px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top">
                                  <a href="https://api.hypremium.com/static/static/contracts/privacy_policy_text" style="text-decoration: none; color: #ffffff">Privacy Policy</a>
                                  <span>&nbsp;&nbsp;</span>
                                  <a href="https://api.hypremium.com/static/static/contracts/terms_of_service_text" style="text-decoration: none; color: #ffffff">Terms</a>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>
</html>`
	warehouseRejectedReturnEmail = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8">
<meta http-equiv="X-UA-Compatible" content="IE=edge">
<meta name="format-detection" content="telephone=no">
<meta name="x-apple-disable-message-reformatting">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title></title>
<style type="text/css">
@media screen {
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 400;
		src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvl4jLazX3dA.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 400;
		src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvk4jLazX3dGTP.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 500;
		src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveRhf6Xl7Glw.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 500;
		src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveQhf6Xl7Gl3LX.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 700;
		src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eRhf6Xl7Glw.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 700;
		src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eQhf6Xl7Gl3LX.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 800;
		src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eRhf6Xl7Glw.woff2) format('woff2');
		unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
	}
	@font-face {
		font-family: 'Fira Sans';
		font-style: normal;
		font-weight: 800;
		src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eQhf6Xl7Gl3LX.woff2) format('woff2');
		unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
	}
}

#outlook a {
	padding: 0;
}

.ExternalClass,
.ReadMsgBody {
	width: 100%%;
}

.ExternalClass,
.ExternalClass p,
.ExternalClass td,
.ExternalClass div,
.ExternalClass span,
.ExternalClass font {
	line-height: 100%%;
}

div[style*="margin: 14px 0;"],
div[style*="margin: 16px 0;"] {
	margin: 0 !important;
}

@media only screen and (min-width:621px) {
	.pc-container {
		width: 620px !important;
	}
}

@media only screen and (max-width:620px) {
	.pc-footer-box-s3,
	.pc-header-box-s3 .pc-header-box-in {
		padding-left: 30px !important;
		padding-right: 30px !important
	}
	.pc-footer-row-s2 .pc-footer-row-col {
		width: 100%% !important
	}
}

@media only screen and (max-width:525px) {
	.pc-header-box-s3 .pc-header-box-in {
		padding: 25px 20px 20px !important
	}
	.pc-spacing.pc-m-header-2 td {
		font-size: 53px !important;
		height: 53px !important;
		line-height: 53px !important
	}
	.pc-header-cta-s2 .pc-header-cta-title {
		font-size: 30px !important;
		line-height: 1.42 !important
	}
	.pc-footer-text-s2 br,
	.pc-header-cta-text br,
	.pc-header-cta-title br {
		display: none !important
	}
	.pc-footer-box-s3 {
		padding: 15px 20px 25px !important
	}
}
</style>
<!--[if mso]>
<style type="text/css">
.pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
</style>
<![endif]-->
<!--[if gte mso 9]>
<xml>
<o:OfficeDocumentSettings>
	<o:AllowPNG/>
	<o:PixelsPerInch>96</o:PixelsPerInch>
</o:OfficeDocumentSettings>
</xml>
<![endif]-->
</head>
<body class="pc-fb-font" bgcolor="#f4f4f4" style="background-color: #f4f4f4; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; width: 100%% !important; Margin: 0 !important; padding: 0; line-height: 1.5; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%">
<table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%" border="0" cellpadding="0" cellspacing="0">
<tbody>
	<tr>
		<td style="padding: 0; vertical-align: top;" align="center" valign="top">
			<!--[if (gte mso 9)|(IE)]>
	<table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
	<![endif]-->
			<table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
				<tbody>
					<tr>
						<td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
									</tr>
								</tbody>
							</table>
							<!-- START MODULE: Header 2 -->
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td class="pc-header-box-s3" background="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-return-shipping/hwhite1x-4vx.png" style="vertical-align: top; background-color: #ffffff; background-image: url('https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-return-shipping/hwhite1x-4vx.png'); background-position: top center; background-size: cover; width: 600px; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" width="600" valign="top" bgcolor="#ffffff">
											<!--[if gte mso 9]>
				<v:rect xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false" style="width:600px;height:784px">
						<v:fill type="frame" src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-return-shipping/hwhite1x-4vx.png" color="#1B1B1B"></v:fill>
						<v:textbox inset="40px,34px,40px,55px">
								<div>
				<![endif]-->
											<div class="pc-header-box-in" style="padding: 34px 40px 55px;">
												<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
													<tbody>
														<tr>
															<td align="center" style="vertical-align: top;" valign="top">
																<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 130px;" width="130">
																	<tbody>
																		<tr>
																			<td style="vertical-align: top;" valign="top"> <a href="https://www.hypremium.com/" style="text-decoration: none;">
																				<img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-return-shipping/hypremium2x-bly.png" width="130" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; Margin: 0 auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 700; color: #ffffff;">
																		</a> </td>
																		</tr>
																	</tbody>
																</table>
															</td>
														</tr>
														<tr>
															<td style="vertical-align: top;" valign="top">
																<table class="pc-spacing pc-m-header-2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																	<tbody>
																		<tr>
																			<td style="vertical-align: top; height: 61px; line-height: 61px; font-size: 61px;" valign="top">&nbsp;</td>
																		</tr>
																	</tbody>
																</table>
															</td>
														</tr>
														<tr>
															<td style="vertical-align: top;" valign="top">
																<table class="pc-header-cta-s2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																	<tbody>
																		<tr>
																			<td style="vertical-align: top;" valign="top">
																				<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																					<tbody>
																						<tr>
																							<td class="pc-header-cta-title pc-fb-font;color:yes" style="vertical-align: top; padding: 12px 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #000000" valign="top" align="center">Seller Return<br>Tracking</td>
																						</tr>
																						<tr>
																							<td style="vertical-align: top; padding: 30px 0 0 0; text-align: center;" valign="top" align="center"> <img src="%v" width="285" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; color: #ffffff; max-width: 100%%; height: auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; Margin: 0 auto;"> </td>
																						</tr>
																						<tr>
																							<td class="pc-header-cta-text pc-fb-font" style="vertical-align: top; padding: 30px 0 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; letter-spacing: -0.2px; color: #4a4a4a" valign="top" align="center">We have shipped your item back to you. You can use the following link to track your package. Please be aware that it can take up to 24 hours for tracking to update.</td>
																						</tr>
																						<tr>
																							<td style="vertical-align: top;" valign="top">
																								<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
																									<tbody>
																										<tr>
																											<td style="vertical-align: top; height: 24px; line-height: 24px; font-size: 24px;" valign="top">&nbsp;</td>
																										</tr>
																									</tbody>
																								</table>
																							</td>
																						</tr>
																						<tr>
																							<td style="vertical-align: top; padding: 5px 0;" valign="top" align="center">
																								<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: auto;">
																									<tbody>
																										<tr>
																											<td style="vertical-align: top; border-radius: 8px; text-align: center; background-color: #ffffff; color: #4a4a4a" valign="top" bgcolor="#ffffff" align="center"> <a href="https://www.ups.com/track?loc=en_US&tracknum=%v" style="line-height: 1.5; text-decoration: none; margin: 0; padding: 13px 17px; white-space: nowrap; border-radius: 8px; font-weight: 500; display: inline-block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; cursor: pointer; background-color: #ffffff; color: #4a4a4a; border: 1px solid rgb(0, 0, 0)" bgcolor="#ffffff">TRACKING </a> </td>
																										</tr>
																									</tbody>
																								</table>
																							</td>
																						</tr>
																					</tbody>
																				</table>
																			</td>
																		</tr>
																	</tbody>
																</table>
															</td>
														</tr>
													</tbody>
												</table>
											</div>
											<!--[if gte mso 9]>
				</div>
				<p style="margin:0;mso-hide:all">
						<o:p xmlns:o="urn:schemas-microsoft-com:office:office">&nbsp;</o:p>
				</p>
				</v:textbox>
				</v:rect>
				<![endif]-->
										</td>
									</tr>
								</tbody>
							</table>
							<!-- END MODULE: Header 2 -->
							<!-- START MODULE: Footer 4 -->
							<table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
									</tr>
								</tbody>
							</table>
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td class="pc-footer-box-s3" style="vertical-align: top; padding: 31px 40px 39px; background-color: #1B1B1B; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#1B1B1B">
											<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
												<tbody>
													<tr>
														<td class="pc-footer-row-s2" style="vertical-align: top;" valign="top">
															<!--[if (gte mso 9)|(IE)]>
										<table width="100%%" border="0" cellspacing="0" cellpadding="0">
												<tr>
														<td width="260" style="width:260px;" valign="top">
										<![endif]-->
															<table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="left" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
																<tbody>
																	<tr>
																		<td class="pc-footer-text-s2 pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"> <a style="text-decoration: none; cursor: text; color: #ffffff"></a><a style="color: #ffffff; text-decoration: none;" href="https://www.hypremium.com/">Hypremium.com</a> </td>
																	</tr>
																</tbody>
															</table>
															<!--[if (gte mso 9)|(IE)]>
										</td>
										<td width="260" style="width:260px;" align="right">
										<![endif]-->
															<table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="right" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
																<tbody>
																	<tr>
																		<td style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top" align="left"> <a style="text-decoration: none;" href="https://twitter.com/hypremium">
																		<img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-return-shipping/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
																</a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none;" href="https://www.instagram.com/hypremium/">
																		<img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-return-shipping/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
																</a> </td>
																	</tr>
																</tbody>
															</table>
															<!--[if (gte mso 9)|(IE)]>
										</td></tr></table>
										<![endif]-->
														</td>
													</tr>
												</tbody>
											</table>
											<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
												<tbody>
													<tr>
														<td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
													</tr>
												</tbody>
											</table>
											<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
												<tbody>
													<tr>
														<td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top"> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/privacy_policy_text">Privacy Policy </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/terms_of_service_text">Terms</a> </td>
													</tr>
												</tbody>
											</table>
										</td>
									</tr>
								</tbody>
							</table>
							<!-- END MODULE: Footer 4 -->
							<table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
								<tbody>
									<tr>
										<td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
									</tr>
								</tbody>
							</table>
						</td>
					</tr>
				</tbody>
			</table>
			<!--[if (gte mso 9)|(IE)]>
	</td></tr></table>
	<![endif]-->
		</td>
	</tr>
</tbody>
</table>
</body>

</html>`
	warehouseErroredEmailToSeller = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 400;
        src: local('Libre Franklin'), local('LibreFranklin-Regular'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zE.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zc.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 500;
        src: local('Libre Franklin Medium'), local('LibreFranklin-Medium'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 700;
        src: local('Libre Franklin Bold'), local('LibreFranklin-Bold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 800;
        src: local('Libre Franklin ExtraBold'), local('LibreFranklin-ExtraBold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q1s.woff2') format('woff2');
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-sm-p-25-30 {
        padding: 25px 30px !important
      }
      .pc-sm-w-100pc {
        width: 100%% !important
      }
      .pc-sm-p-30-10 {
        padding: 30px 10px !important
      }
      .pc-sm-fs-30 {
        font-size: 30px !important
      }
      .pc-sm-fs-18 {
        font-size: 18px !important
      }
      .pc-sm-mw-100pc {
        max-width: 100%% !important;
        min-width: 100%% !important
      }
      .pc-sm-fs-20 {
        font-size: 20px !important
      }
      .pc-sm-p-35-30 {
        padding: 35px 30px !important
      }
      .pc-sm-p-31-30-39 {
        padding: 31px 40px 39px !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-xs-p-15-20 {
        padding: 15px 20px !important
      }
      .pc-xs-p-25-0 {
        padding: 25px 0 !important
      }
      .pc-xs-fs-16 {
        font-size: 16px !important
      }
      .pc-xs-br-disabled br {
        display: none !important
      }
      .pc-xs-p-25-20 {
        padding: 25px 20px !important
      }
      .pc-xs-p-15-20-25 {
        padding: 15px 20px 25px !important
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-content-box-s3 {
        padding: 35px 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-content-box-s3 {
        padding: 25px 20px !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type=”text/css”>
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body style="width: 100%% !important; margin: 0; padding: 0; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" marginheight="0" marginwidth="0" class="">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; background-color: #f4f4f4" width="100%%" border="0" cellpadding="0" cellspacing="0" class="pc-email-body" bgcolor="#f4f4f4">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top"> 
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- BEGIN MODULE: Menu 7 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-25-30 pc-xs-p-15-20" style="vertical-align: top; padding: 29px 40px; background-color: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#ffffff">
                          <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellspacing="0" cellpadding="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <span style="mso-hide: all; font-size: 1px; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;">&nbsp;</span>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="130" style="width: 130px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                            <tbody>
                              <tr>
                                <td align="center" style="vertical-align: top; padding: 10px 0;" valign="top">
                                  <table align="center" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top;" valign="top">
                                          <a href="http://hypremium.com" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-cancelled/email-logo-black-790.png" width="130" height="22" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 500; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td align="right" style="vertical-align: top; padding: 13px 0 10px;" valign="top">
                                  <table class="pc-sm-w-100pc" align="right" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 10px; line-height: 1.3; text-align: center; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" valign="top" align="center">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-cancelled/twitter-dark.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-cancelled/instagram-dark.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Menu 7 -->
                  <!-- BEGIN MODULE: Transactional 15 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-30-10 pc-xs-p-25-0" style="vertical-align: top; padding: 40px 20px; background: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top">
                          <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="line-height: 1.429; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; color: #fc3d39; padding: 0 20px; vertical-align: top" valign="top">
                                  Order #%v
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-30 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #151515; padding: 0 20px; vertical-align: top;" valign="top">Hello, </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-18 pc-xs-fs-16 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1.5; letter-spacing: -0.2px; color: #9B9B9B; vertical-align: top; padding: 0 20px; vertical-align: top;" valign="top">The order for your listing has been cancelled. <br><br>The reason for the cancellation is the following: Buyer Payment Processing Issue. <br><br> If you have already shipped this item, it will be returned to you. If you have not yet shipped this item, please do not do so. The original shipping label has been deactivated. <br><br> Please note that there will be no penalties against your account, you will not be charged for shipping and your account will not lose any points.</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 20px; line-height: 0; font-size: 0;" height="20" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td class="pc-row" style="vertical-align: top; font-size: 0;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Shipping address</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v&nbsp;<br>%v <br>%v, %v %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Sale Price</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">$%v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 10px; line-height: 0; font-size: 0;" height="10" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="padding: 0 10px; vertical-align: top;">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 5px 10px;" valign="top">
                                          <table border="0" cellpadding="0" cellspacing="0" role="presentation">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top; border-radius: 8px; padding: 14px 19px; background-color: #000000; text-align: center" valign="top" bgcolor="#000000" align="center">
                                                  <a class="pc-fb-font" href="http://help.hypremium.com" style="text-decoration: none; word-break: break-word; line-height: 1.5; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: 500; color: #ffffff;">Help Center</a>
                                                </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; padding: 0 20px;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <th class="pc-fb-font" style="text-align: left; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 400px; color: #151515;" align="left">
                                          Item
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 44px; color: #151515;" align="right">
                                          Qty
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; padding: 10px 0; width: 56px; color: #151515;" align="right">
                                          Price
                                        </th>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 20px 10px 20px 0; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="400"><tr><td width="120" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 120px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 0 20px 0 0;" valign="top">
                                                    <img class="pc-fb-font" src="%v" width="100" alt="" style="border: 0; outline: 0; line-height: 100%%; -ms-interpolation-mode: bicubic; display: block;" height="">
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 280px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 9px 0 0;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.3px; line-height: 1.556; font-weight: 500; font-size: 18px; color: #151515; vertical-align: top; padding: 0 0 4px 0;" valign="top">%v</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.2px; line-height: 1.5; font-size: 16px; color: #9B9B9B; vertical-align: top;" valign="top"><strong>Size:</strong> %v | <strong>Condition:</strong> New<br>SKU: %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 10px 20px 0; text-align: right; color: #9B9B9B; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top" align="right">1</td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 0 20px; text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; color: #151515;" valign="top" align="right">
                                          $%v
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Transactional 15 -->
                  <!-- BEGIN MODULE: Content 16 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-content-box-s3" style="vertical-align: top; padding: 40px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: middle;" valign="middle">
                                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 30px;" width="30">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-cancelled/app-icon-with-white-glow--cku.png" alt="" style="border: 0; text-decoration: none; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; width: 30px;" width="30" height="30"> </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: middle; padding-left: 10px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #ffffff" valign="middle">Help Center</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.56; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; letter-spacing: -0.2px; color: #ffffff" valign="top">Please feel free to contact us if you have any questions or concerns at support@hypremium.com<br><br>If you didn’t make this change or if you believe an unauthorized person has accessed your account, go to support@hypremium.com to reset your password immediately.<br><br>Hypremium Support</td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Content 16 -->
                  <!-- BEGIN MODULE: Footer 4 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-31-30-39 pc-xs-p-15-20-25" style="vertical-align: top; padding: 31px 40px 39px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="260" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td class="pc-xs-br-disabled pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"><strong>Hypremium.com</strong></td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="260" align="right" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" border="0" cellpadding="0" cellspacing="0" align="right" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td align="left" style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-cancelled/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/seller-cancelled/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td height="10" style="height: 10px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top">
                                  <a href="https://api.hypremium.com/static/static/contracts/privacy_policy_text" style="text-decoration: none; color: #ffffff">Privacy Policy</a>
                                  <span>&nbsp;&nbsp;</span>
                                  <a href="https://api.hypremium.com/static/static/contracts/terms_of_service_text" style="text-decoration: none; color: #ffffff">Terms</a>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>
</html>`
	warehouseErroredEmailToBuyer = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 400;
        src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvl4jLazX3dA.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 400;
        src: local('Fira Sans Regular'), local('FiraSans-Regular'), url(https://fonts.gstatic.com/s/firasans/v8/va9E4kDNxMZdWfMOD5Vvk4jLazX3dGTP.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 500;
        src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveRhf6Xl7Glw.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 500;
        src: local('Fira Sans Medium'), local('FiraSans-Medium'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnZKveQhf6Xl7Gl3LX.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 700;
        src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eRhf6Xl7Glw.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 700;
        src: local('Fira Sans Bold'), local('FiraSans-Bold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnLK3eQhf6Xl7Gl3LX.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 800;
        src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eRhf6Xl7Glw.woff2) format('woff2');
        unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
      }
      @font-face {
        font-family: 'Fira Sans';
        font-style: normal;
        font-weight: 800;
        src: local('Fira Sans ExtraBold'), local('FiraSans-ExtraBold'), url(https://fonts.gstatic.com/s/firasans/v8/va9B4kDNxMZdWfMOD5VnMK7eQhf6Xl7Gl3LX.woff2) format('woff2');
        unicode-range: U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type="text/css">
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body class="pc-fb-font" bgcolor="#f4f4f4" style="background-color: #f4f4f4; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; width: 100%% !important; Margin: 0 !important; padding: 0; line-height: 1.5; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%" border="0" cellpadding="0" cellspacing="0">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- START MODULE: Header 2 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-header-box-s3" background="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hwhite3x-dum.png" style="vertical-align: top; background-color: #ffffff; background-image: url('https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hwhite3x-dum.png'); background-position: top center; background-size: cover; width: 600px; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" width="600" valign="top" bgcolor="#ffffff">
                          <!--[if gte mso 9]>
            <v:rect xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false" style="width:600px;height:784px">
                <v:fill type="frame" src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hwhite3x-dum.png" color="#1B1B1B"></v:fill>
                <v:textbox inset="40px,34px,40px,55px">
                    <div>
            <![endif]-->
                          <div class="pc-header-box-in" style="padding: 34px 40px 55px;">
                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                              <tbody>
                                <tr>
                                  <td align="center" style="vertical-align: top;" valign="top">
                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 130px;" width="130">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top;" valign="top"> <a href="https://www.hypremium.com/" style="text-decoration: none;">
                                            <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/hypremium2x-pf3.png" width="130" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; Margin: 0 auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 700; color: #ffffff;">
                                        </a> </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top;" valign="top">
                                    <table class="pc-spacing pc-m-header-2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; height: 61px; line-height: 61px; font-size: 61px;" valign="top">&nbsp;</td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top;" valign="top">
                                    <table class="pc-header-cta-s2" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-header-cta-title pc-fb-font;color:yes" style="vertical-align: top; padding: 12px 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #000000" valign="top" align="center">Your order has been <br>cancelled due to payment processing issues.</td>
                                                </tr>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 30px 0 0 0; text-align: center;" valign="top" align="center"> <img src="%v" width="285" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; color: #ffffff; max-width: 100%%; height: auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; Margin: 0 auto;"> </td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-header-cta-text pc-fb-font" style="vertical-align: top; padding: 30px 0 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; letter-spacing: -0.2px; color: #4a4a4a" valign="top" align="center">Your payment was declined for the %v. At this time your order has been cancelled. Please update your payment information. <br><br>If the item has shipped, it will be returned to the seller. We apologize for the inconvenience, you will be fully refunded. Please contact us at support@hypremium.com if you have any further questions</td>
                                                </tr>
                                                <tr>
                                                  <td style="vertical-align: top;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td style="vertical-align: top; height: 24px; line-height: 24px; font-size: 24px;" valign="top">&nbsp;</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 5px 0;" valign="top" align="center">
                                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: auto;">
                                                      <tbody>
                                                        <tr>
                                                          <td style="vertical-align: top; border-radius: 8px; text-align: center; background-color: #ffffff; color: #4a4a4a" valign="top" bgcolor="#ffffff" align="center"> <a href="https://help.hypremium.com/contact/contact-us" style="line-height: 1.5; text-decoration: none; margin: 0; padding: 13px 17px; white-space: nowrap; border-radius: 8px; font-weight: 500; display: inline-block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; cursor: pointer; background-color: #ffffff; color: #4a4a4a; border: 0.9375px solid rgb(0, 0, 0)" bgcolor="#ffffff">CONTACT US</a> </td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </td>
                                </tr>
                              </tbody>
                            </table>
                          </div>
                          <!--[if gte mso 9]>
            </div>
            <p style="margin:0;mso-hide:all">
                <o:p xmlns:o="urn:schemas-microsoft-com:office:office">&nbsp;</o:p>
            </p>
            </v:textbox>
            </v:rect>
            <![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Header 2 -->
                  <!-- START MODULE: Footer 4 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-footer-box-s3" style="vertical-align: top; padding: 31px 40px 39px; background-color: #1B1B1B; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#1B1B1B">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-footer-row-s2" style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]>
                        <table width="100%%" border="0" cellspacing="0" cellpadding="0">
                            <tr>
                                <td width="260" style="width:260px;" valign="top">
                        <![endif]-->
                                  <table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="left" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td class="pc-footer-text-s2 pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"> <a style="text-decoration: none; cursor: text; color: #ffffff"></a><a style="color: #ffffff; text-decoration: none;" href="https://www.hypremium.com/">Hypremium.com</a> </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]>
                        </td>
                        <td width="260" style="width:260px;" align="right">
                        <![endif]-->
                                  <table class="pc-footer-row-col" border="0" cellpadding="0" cellspacing="0" align="right" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top" align="left"> <a style="text-decoration: none;" href="https://twitter.com/hypremium">
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
                                    </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none;" href="https://www.instagram.com/hypremium/">
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/order-inauthentic/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
                                    </a> </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]>
                        </td></tr></table>
                        <![endif]-->
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                          </table>
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top"> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/privacy_policy_text">Privacy Policy </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/terms_of_service_text">Terms</a> </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>

</html>`
	orderConfirmationToBuyer = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 400;
        src: local('Libre Franklin'), local('LibreFranklin-Regular'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zE.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zc.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 500;
        src: local('Libre Franklin Medium'), local('LibreFranklin-Medium'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 700;
        src: local('Libre Franklin Bold'), local('LibreFranklin-Bold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 800;
        src: local('Libre Franklin ExtraBold'), local('LibreFranklin-ExtraBold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q1s.woff2') format('woff2');
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-sm-p-25-30 {
        padding: 25px 30px !important
      }
      .pc-sm-w-100pc {
        width: 100%% !important
      }
      .pc-sm-p-30-10 {
        padding: 30px 10px !important
      }
      .pc-sm-fs-30 {
        font-size: 30px !important
      }
      .pc-sm-fs-18 {
        font-size: 18px !important
      }
      .pc-sm-mw-100pc {
        max-width: 100%% !important;
        min-width: 100%% !important
      }
      .pc-sm-fs-20 {
        font-size: 20px !important
      }
      .pc-sm-p-35-30 {
        padding: 35px 30px !important
      }
      .pc-sm-p-31-30-39 {
        padding: 31px 40px 39px !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-xs-p-15-20 {
        padding: 15px 20px !important
      }
      .pc-xs-p-25-0 {
        padding: 25px 0 !important
      }
      .pc-xs-fs-16 {
        font-size: 16px !important
      }
      .pc-xs-br-disabled br {
        display: none !important
      }
      .pc-xs-p-25-20 {
        padding: 25px 20px !important
      }
      .pc-xs-p-15-20-25 {
        padding: 15px 20px 25px !important
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-content-box-s3 {
        padding: 35px 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-content-box-s3 {
        padding: 25px 20px !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type=”text/css”>
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body style="width: 100%% !important; margin: 0; padding: 0; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" marginheight="0" marginwidth="0" class="">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; background-color: #f4f4f4" width="100%%" border="0" cellpadding="0" cellspacing="0" class="pc-email-body" bgcolor="#f4f4f4">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- BEGIN MODULE: Menu 7 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-25-30 pc-xs-p-15-20" style="vertical-align: top; padding: 29px 40px; background-color: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#ffffff">
                          <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellspacing="0" cellpadding="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <span style="mso-hide: all; font-size: 1px; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;">&nbsp;</span>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="130" style="width: 130px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                            <tbody>
                              <tr>
                                <td align="center" style="vertical-align: top; padding: 10px 0;" valign="top">
                                  <table align="center" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top;" valign="top">
                                          <a href="http://hypremium.com" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/buyer-order-confirmation/email-logo-black-790.png" width="130" height="22" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 500; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td align="right" style="vertical-align: top; padding: 13px 0 10px;" valign="top">
                                  <table class="pc-sm-w-100pc" align="right" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 10px; line-height: 1.3; text-align: center; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" valign="top" align="center">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/buyer-order-confirmation/twitter-dark.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/buyer-order-confirmation/instagram-dark.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Menu 7 -->
                  <!-- BEGIN MODULE: Transactional 7 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-30-10 pc-xs-p-25-0" style="vertical-align: top; padding: 40px 20px; background: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top">
                          <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="line-height: 1.429; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; color: #4a4a4a; vertical-align: top; padding: 0 20px" valign="top">
                                  Order #%v
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-30 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #000000; padding: 0 20px; vertical-align: top" valign="top">Hello, </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-18 pc-xs-fs-16 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1.5; letter-spacing: -0.2px; color: #9B9B9B; padding: 0 20px; vertical-align: top;" valign="top">Thanks for shopping with us. <br>We've received your order and we will notify you when your order has shipped.</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-size: 0;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Order Number</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top"><strong>#%v</strong></td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Order Date</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 10px; line-height: 0; font-size: 0;" height="10" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-size: 0;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Shipping Address</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v<br>%v <br>%v, %v %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; height: 20px; line-height: 0; font-size: 0;" height="20" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="padding: 0 20px; vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <th class="pc-fb-font" style="text-align: left; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 400px; color: #151515;" align="left">
                                          Item
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 44px; color: #151515;" align="right">
                                          Qty
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; padding: 10px 0; width: 56px; color: #151515;" align="right">
                                          Price
                                        </th>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 20px 10px 20px 0; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="400"><tr><td width="120" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 120px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 0 20px 0 0;" valign="top">
                                                    <img class="pc-fb-font" src="%v" width="100" alt="" style="border: 0; outline: 0; line-height: 100%%; -ms-interpolation-mode: bicubic; display: block;" height="">
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 280px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 9px 0 0;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.3px; line-height: 1.556; font-weight: 500; font-size: 18px; color: #151515; vertical-align: top; padding: 0 0 4px 0;" valign="top">%v</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.2px; line-height: 1.5; font-size: 16px; color: #9B9B9B; vertical-align: top;" valign="top"><strong>Size:</strong> %v | <strong>Condition</strong>: New<br>SKU: %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 10px 20px 0; text-align: right; color: #9B9B9B; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top" align="right">
                                          1
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 0 20px; text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; color: #151515;" valign="top" align="right">
                                          $%v
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Transactional 7 -->
                  <!-- BEGIN MODULE: Content 16 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-content-box-s3" style="vertical-align: top; padding: 40px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: middle;" valign="middle">
                                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 30px;" width="30">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/buyer-order-confirmation/app-icon-with-white-glow--cku.png" alt="" style="border: 0; text-decoration: none; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; width: 30px;" width="30" height="30"> </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: middle; padding-left: 10px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #ffffff" valign="middle">Help Center</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.56; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; letter-spacing: -0.2px; color: #ffffff" valign="top">Please feel free to contact us if you have any questions or concerns at support@hypremium.com<br><br><br>Hypremium Support</td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Content 16 -->
                  <!-- BEGIN MODULE: Footer 4 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-31-30-39 pc-xs-p-15-20-25" style="vertical-align: top; padding: 31px 40px 39px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="260" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td class="pc-xs-br-disabled pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"><strong>Hypremium.com</strong></td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="260" align="right" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" border="0" cellpadding="0" cellspacing="0" align="right" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td align="left" style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/buyer-order-confirmation/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/buyer-order-confirmation/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td height="10" style="height: 10px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top">
                                  <a href="https://api.hypremium.com/static/static/contracts/privacy_policy_text" style="text-decoration: none; color: #ffffff">Privacy Policy</a>
                                  <span>&nbsp;&nbsp;</span>
                                  <a href="https://api.hypremium.com/static/static/contracts/terms_of_service_text" style="text-decoration: none; color: #ffffff">Terms</a>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>
</html>`
	failedToShipBuyer = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 400;
        src: local('Libre Franklin'), local('LibreFranklin-Regular'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zE.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zc.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 500;
        src: local('Libre Franklin Medium'), local('LibreFranklin-Medium'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 700;
        src: local('Libre Franklin Bold'), local('LibreFranklin-Bold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 800;
        src: local('Libre Franklin ExtraBold'), local('LibreFranklin-ExtraBold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q1s.woff2') format('woff2');
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-sm-p-34-30-55 {
        padding: 34px 30px 55px !important
      }
      .pc-sm-p-25-30 {
        padding: 25px 30px !important
      }
      .pc-sm-w-100pc {
        width: 100%% !important
      }
      .pc-sm-p-30-20 {
        padding: 30px 20px !important
      }
      .pc-sm-fs-30 {
        font-size: 30px !important
      }
      .pc-sm-fs-20 {
        font-size: 20px !important
      }
      .pc-sm-fs-18 {
        font-size: 18px !important
      }
      .pc-sm-p-30-10 {
        padding: 30px 10px !important
      }
      .pc-sm-mw-100pc {
        min-width: 100%% !important
      }
      .pc-sm-p-35-30 {
        padding: 35px 30px !important
      }
      .pc-sm-p-37-30-40 {
        padding: 37px 30px 40px !important
      }
      .pc-sm-p-31-30-39 {
        padding: 31px 40px 39px !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-xs-p-25-20-20 {
        padding: 25px 20px 20px !important
      }
      .pc-xs-h-53 {
        height: 53px !important
      }
      .pc-xs-fs-30 {
        font-size: 30px !important
      }
      .pc-xs-lh-1-42 {
        line-height: 1.42 !important
      }
      .pc-xs-br-disabled br {
        display: none !important
      }
      .pc-xs-p-15-20 {
        padding: 15px 20px !important
      }
      .pc-xs-p-25-10 {
        padding: 25px 10px !important
      }
      .pc-xs-fs-16 {
        font-size: 16px !important
      }
      .pc-xs-p-25-0 {
        padding: 25px 0 !important
      }
      .pc-xs-p-25-20 {
        padding: 25px 20px !important
      }
      .pc-xs-fs-14 {
        font-size: 14px !important
      }
      .pc-xs-p-15-20-25 {
        padding: 15px 20px 25px !important
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-content-box-s3 {
        padding: 35px 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-content-box-s3 {
        padding: 25px 20px !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type=”text/css”>
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body style="width: 100%% !important; margin: 0; padding: 0; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" marginheight="0" marginwidth="0" class="">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; background-color: #f4f4f4" width="100%%" border="0" cellpadding="0" cellspacing="0" class="pc-email-body" bgcolor="#f4f4f4">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- BEGIN MODULE: Menu 7 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-25-30 pc-xs-p-15-20" style="vertical-align: top; padding: 29px 40px; background-color: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#ffffff">
                          <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellspacing="0" cellpadding="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <span style="mso-hide: all; font-size: 1px; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;">&nbsp;</span>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="130" style="width: 130px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                            <tbody>
                              <tr>
                                <td align="center" style="vertical-align: top; padding: 10px 0;" valign="top">
                                  <table align="center" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top;" valign="top">
                                          <a href="https://www.hypremium.com/" style="text-decoration: none;"><img src="images/email-logo-black-790.png" width="130" height="22" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 500; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td align="right" style="vertical-align: top; padding: 13px 0 10px;" valign="top">
                                  <table class="pc-sm-w-100pc" align="right" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 10px; line-height: 1.3; text-align: center; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" valign="top" align="center">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="images/twitter-dark.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="images/instagram-dark.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Menu 7 -->
                  <!-- BEGIN MODULE: Transactional 5 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-30-10 pc-xs-p-25-0" style="vertical-align: top; padding: 40px 20px; background: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top">
                          <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="line-height: 1.429; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; color: #4a4a4a; vertical-align: top; padding: 0 20px" valign="top">
                                  Order #%v
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-30 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #151515; padding: 0 20px; vertical-align: top" valign="top">Hello, </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-18 pc-xs-fs-16 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1.5; letter-spacing: -0.2px; color: #9B9B9B; padding: 0 20px; vertical-align: top;" valign="top">Unfortunately, the seller has not shipped your order in time.<br><br>Per our Terms &amp; Conditions this order has been cancelled and a full refund has been issued. Please allow 7-10 business days for the funds to appear in your original payment method.&nbsp;</td>
                              </tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; font-size: 0;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #000000" valign="top">Order Number</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top"><strong>#%v</strong></td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Order Date</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v</td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 10px; line-height: 0; font-size: 0;" height="10" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td height="20" valign="top" style="vertical-align: top; height: 20px; line-height: 0; font-size: 0;">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; padding: 0 20px" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <th class="pc-fb-font" style="text-align: left; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 400px; color: #151515;" align="left">
                                          Item
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 44px; color: #151515;" align="right">Qty</th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; padding: 10px 0; width: 56px; color: #151515;" align="right">
                                          Refund
                                        </th>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 20px 10px 20px 0; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="400"><tr><td width="120" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 120px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 0 20px 0 0;" valign="top">
                                                    <img class="pc-fb-font" src="%v" width="100" alt="" style="border: 0; outline: 0; line-height: 100%%; -ms-interpolation-mode: bicubic; display: block;" height="">
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 280px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 9px 0 0;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.3px; line-height: 1.556; font-weight: 500; font-size: 18px; color: #151515; vertical-align: top; padding: 0 0 4px 0;" valign="top">%v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 10px 20px 0; text-align: right; color: #9B9B9B; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top" align="right">
                                          1
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 0 20px; text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; color: #151515;" valign="top" align="right">$%v</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Transactional 5 -->
                  <!-- BEGIN MODULE: Content 16 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-content-box-s3" style="vertical-align: top; padding: 40px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: middle;" valign="middle">
                                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 30px;" width="30">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top;" valign="top"> <img src="images/app-icon-with-white-glow--cku.png" alt="" style="border: 0; text-decoration: none; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; width: 30px;" width="30" height="30"> </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: middle; padding-left: 10px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #ffffff" valign="middle">Help Center</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.56; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; letter-spacing: -0.2px; color: #ffffff" valign="top">Please feel free to contact us if you have any questions or concerns at support@hypremium.com<br><br>Hypremium Support</td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Content 16 -->
                  <!-- BEGIN MODULE: Footer 4 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-31-30-39 pc-xs-p-15-20-25" style="vertical-align: top; padding: 31px 40px 39px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="260" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td class="pc-xs-br-disabled pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"><strong>Hypremium.com</strong></td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="260" align="right" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" border="0" cellpadding="0" cellspacing="0" align="right" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td align="left" style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="images/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="images/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td height="10" style="height: 10px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top">
                                  <a href="https://api.hypremium.com/static/static/contracts/privacy_policy_text" style="text-decoration: none; color: #ffffff">Privacy Policy</a>
                                  <span>&nbsp;&nbsp;</span>
                                  <a href="https://api.hypremium.com/static/static/contracts/terms_of_service_text" style="text-decoration: none; color: #ffffff">Terms</a>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>
</html>`
	failedToShipSeller = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
  <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <meta name="format-detection" content="telephone=no">
  <meta name="x-apple-disable-message-reformatting">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title></title>
  <style type="text/css">
    @media screen {
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 400;
        src: local('Libre Franklin'), local('LibreFranklin-Regular'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zE.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizDREVItHgc8qDIbSTKq4XkRiUf2zc.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 500;
        src: local('Libre Franklin Medium'), local('LibreFranklin-Medium'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi3s-CI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 700;
        src: local('Libre Franklin Bold'), local('LibreFranklin-Bold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi2k_iI0q1s.woff2') format('woff2');
      }
      @font-face {
        font-family: 'Libre Franklin';
        font-style: normal;
        font-weight: 800;
        src: local('Libre Franklin ExtraBold'), local('LibreFranklin-ExtraBold'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q10.woff') format('woff'), url('https://fonts.gstatic.com/s/librefranklin/v2/jizAREVItHgc8qDIbSTKq4XkRi24_SI0q1s.woff2') format('woff2');
      }
    }

    #outlook a {
      padding: 0;
    }

    .ExternalClass,
    .ReadMsgBody {
      width: 100%%;
    }

    .ExternalClass,
    .ExternalClass p,
    .ExternalClass td,
    .ExternalClass div,
    .ExternalClass span,
    .ExternalClass font {
      line-height: 100%%;
    }

    div[style*="margin: 14px 0;"],
    div[style*="margin: 16px 0;"] {
      margin: 0 !important;
    }

    @media only screen and (min-width:621px) {
      .pc-container {
        width: 620px !important;
      }
    }

    @media only screen and (max-width:620px) {
      .pc-sm-p-34-30-55 {
        padding: 34px 30px 55px !important
      }
      .pc-sm-p-25-30 {
        padding: 25px 30px !important
      }
      .pc-sm-w-100pc {
        width: 100%% !important
      }
      .pc-sm-p-30-20 {
        padding: 30px 20px !important
      }
      .pc-sm-fs-30 {
        font-size: 30px !important
      }
      .pc-sm-fs-20 {
        font-size: 20px !important
      }
      .pc-sm-fs-18 {
        font-size: 18px !important
      }
      .pc-sm-p-30-10 {
        padding: 30px 10px !important
      }
      .pc-sm-mw-100pc {
        min-width: 100%% !important
      }
      .pc-sm-p-35-30 {
        padding: 35px 30px !important
      }
      .pc-sm-p-37-30-40 {
        padding: 37px 30px 40px !important
      }
      .pc-sm-p-31-30-39 {
        padding: 31px 40px 39px !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-xs-p-25-20-20 {
        padding: 25px 20px 20px !important
      }
      .pc-xs-h-53 {
        height: 53px !important
      }
      .pc-xs-fs-30 {
        font-size: 30px !important
      }
      .pc-xs-lh-1-42 {
        line-height: 1.42 !important
      }
      .pc-xs-br-disabled br {
        display: none !important
      }
      .pc-xs-p-15-20 {
        padding: 15px 20px !important
      }
      .pc-xs-p-25-10 {
        padding: 25px 10px !important
      }
      .pc-xs-fs-16 {
        font-size: 16px !important
      }
      .pc-xs-p-25-0 {
        padding: 25px 0 !important
      }
      .pc-xs-p-25-20 {
        padding: 25px 20px !important
      }
      .pc-xs-fs-14 {
        font-size: 14px !important
      }
      .pc-xs-p-15-20-25 {
        padding: 15px 20px 25px !important
      }
    }

    @media only screen and (max-width:620px) {
      .pc-footer-box-s3,
      .pc-header-box-s3 .pc-header-box-in {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
      .pc-content-box-s3 {
        padding: 35px 30px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col {
        width: 100%% !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s3 .pc-header-box-in {
        padding: 25px 20px 20px !important
      }
      .pc-spacing.pc-m-header-2 td {
        font-size: 53px !important;
        height: 53px !important;
        line-height: 53px !important
      }
      .pc-header-cta-s2 .pc-header-cta-title {
        font-size: 30px !important;
        line-height: 1.42 !important
      }
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-content-box-s3 {
        padding: 25px 20px !important
      }
      .pc-footer-box-s3 {
        padding: 15px 20px 25px !important
      }
    }
  </style>
  <!--[if mso]>
  <style type=”text/css”>
    .pc-fb-font{font-family:Helvetica,Arial,sans-serif !important;}
  </style>
  <![endif]-->
  <!--[if gte mso 9]>
  <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
  </xml>
  <![endif]-->
</head>
<body style="width: 100%% !important; margin: 0; padding: 0; -webkit-font-smoothing: antialiased; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" marginheight="0" marginwidth="0" class="">
  <table style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; background-color: #f4f4f4" width="100%%" border="0" cellpadding="0" cellspacing="0" class="pc-email-body" bgcolor="#f4f4f4">
    <tbody>
      <tr>
        <td style="padding: 0; vertical-align: top;" align="center" valign="top">
          <!--[if (gte mso 9)|(IE)]>
      <table width="620" align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="620" align="center" valign="top">
      <![endif]-->
          <table class="pc-container" align="center" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%; Margin: 0 auto; max-width: 620px;" width="100%%" border="0" cellpadding="0" cellspacing="0">
            <tbody>
              <tr>
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top">
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- BEGIN MODULE: Menu 7 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-25-30 pc-xs-p-15-20" style="vertical-align: top; padding: 29px 40px; background-color: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top" bgcolor="#ffffff">
                          <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellspacing="0" cellpadding="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <span style="mso-hide: all; font-size: 1px; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;">&nbsp;</span>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="130" style="width: 130px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                            <tbody>
                              <tr>
                                <td align="center" style="vertical-align: top; padding: 10px 0;" valign="top">
                                  <table align="center" border="0" cellpadding="0" cellspacing="0" style="width: 130px;" width="130" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top;" valign="top">
                                          <a href="https://www.hypremium.com/" style="text-decoration: none;"><img src="images/email-logo-black-790.png" width="130" height="22" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 500; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td><td width="195" style="width: 195px; vertical-align: top;" valign="top"><![endif]-->
                          <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" style="width: 195px;" width="195" role="presentation">
                            <tbody>
                              <tr>
                                <td align="right" style="vertical-align: top; padding: 13px 0 10px;" valign="top">
                                  <table class="pc-sm-w-100pc" align="right" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 10px; line-height: 1.3; text-align: center; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;" valign="top" align="center">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="images/twitter-dark.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="images/instagram-dark.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Menu 7 -->
                  <!-- BEGIN MODULE: Transactional 5 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-30-10 pc-xs-p-25-0" style="vertical-align: top; padding: 40px 20px; background: #ffffff; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1);" valign="top">
                          <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="line-height: 1.429; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; color: #4a4a4a; vertical-align: top; padding: 0 20px" valign="top">
                                  Order #%v
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-30 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #151515; padding: 0 20px; vertical-align: top" valign="top">Hello, </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 15px; line-height: 0; font-size: 0;" height="15" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-sm-fs-18 pc-xs-fs-16 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1.5; letter-spacing: -0.2px; color: #9B9B9B; padding: 0 20px; vertical-align: top;" valign="top">Please do not ship your item as it has already been cancelled.<br><br>Per our Terms &amp; Conditions when you submit an asking price on Hypremium you are making a binding offer to sell that specific item. For the asking price, you have specified and to ship the item within 48 hours. The penalty for failure to complete a sale is a minimum 15% fee (of the sale's price).&nbsp;</td>
                              </tr>
                                <td style="vertical-align: top; height: 25px; line-height: 0; font-size: 0;" height="25" valign="top">&nbsp;</td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td style="vertical-align: top; font-size: 0;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #000000" valign="top">Order Number</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top"><strong>#%v</strong></td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Order Date</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">%v</td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; height: 10px; line-height: 0; font-size: 0;" height="10" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; font-size: 0;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="100%%"><tr><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                  <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Shipping Address</td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-fb-font" style="vertical-align: top; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; color: #151515; padding: 10px 0 0;" valign="top">
                                                    %v <br>%v <br>%v,%v %v
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                  </div>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                            </tbody>
                            <tbody>
                              <tr>
                                <td height="20" valign="top" style="vertical-align: top; height: 20px; line-height: 0; font-size: 0;">&nbsp;</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top; padding: 0 20px" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <th class="pc-fb-font" style="text-align: left; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 400px; color: #151515;" align="left">
                                          Item
                                        </th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; padding: 10px 10px 10px 0; border-bottom: 1px solid #E5E5E5; width: 44px; color: #151515;" align="right">Qty</th>
                                        <th class="pc-fb-font" style="text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; padding: 10px 0; width: 56px; color: #151515;" align="right">
                                          Price
                                        </th>
                                      </tr>
                                    </tbody>
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; padding: 20px 10px 20px 0; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]><table role="presentation" cellspacing="0" cellpadding="0" border="0" width="400"><tr><td width="120" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 120px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 0 20px 0 0;" valign="top">
                                                    <img class="pc-fb-font" src="%v" width="100" alt="" style="border: 0; outline: 0; line-height: 100%%; -ms-interpolation-mode: bicubic; display: block;" height="">
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div style="display: inline-block; max-width: 280px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 9px 0 0;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.3px; line-height: 1.556; font-weight: 500; font-size: 18px; color: #151515; vertical-align: top; padding: 0 0 4px 0;" valign="top">%v</td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; letter-spacing: -0.2px; line-height: 1.5; font-size: 16px; color: #9B9B9B; vertical-align: top;" valign="top"><strong>Size</strong>: %v | <strong>Condition</strong>: New<br>SKU: %v</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 10px 20px 0; text-align: right; color: #9B9B9B; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5;" valign="top" align="right">
                                          1
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: top; padding: 29px 0 20px; text-align: right; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; border-bottom: 1px solid #E5E5E5; color: #151515;" valign="top" align="right">$%v</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Transactional 5 -->
                  <!-- BEGIN MODULE: Content 16 -->
                  <table border="0" cellspacing="0" cellpadding="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 8px; -webkit-text-size-adjust: 100%%; font-size: 8px; line-height: 8px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-content-box-s3" style="vertical-align: top; padding: 40px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: middle;" valign="middle">
                                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 30px;" width="30">
                                            <tbody>
                                              <tr>
                                                <td style="vertical-align: top;" valign="top"> <img src="images/app-icon-with-white-glow--cku.png" alt="" style="border: 0; text-decoration: none; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; width: 30px;" width="30" height="30"> </td>
                                              </tr>
                                            </tbody>
                                          </table>
                                        </td>
                                        <td class="pc-fb-font" style="vertical-align: middle; padding-left: 10px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #ffffff" valign="middle">Help Center</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.56; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; letter-spacing: -0.2px; color: #ffffff" valign="top">Please feel free to contact us if you have any questions or concerns at support@hypremium.com<br><br>Hypremium Support</td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Content 16 -->
                  <!-- BEGIN MODULE: Footer 4 -->
                  <table width="100%%" border="0" cellspacing="0" cellpadding="0" style="width: 100%%;" role="presentation">
                    <tbody>
                      <tr>
                        <td height="8" style="height: 8px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                    <tbody>
                      <tr>
                        <td class="pc-sm-p-31-30-39 pc-xs-p-15-20-25" style="vertical-align: top; padding: 31px 40px 39px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="width: 100%%;" width="100%%" role="presentation">
                            <tbody>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <!--[if (gte mso 9)|(IE)]><table width="100%%" border="0" cellspacing="0" cellpadding="0" role="presentation"><tr><td width="260" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" align="left" border="0" cellpadding="0" cellspacing="0" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td class="pc-xs-br-disabled pc-fb-font" style="vertical-align: top; line-height: 1.43; letter-spacing: -0.2px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; padding: 10px 0; color: #ffffff" valign="top"><strong>Hypremium.com</strong></td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td><td width="260" align="right" style="width: 260px; vertical-align: top;" valign="top"><![endif]-->
                                  <table class="pc-sm-w-100pc" border="0" cellpadding="0" cellspacing="0" align="right" role="presentation">
                                    <tbody>
                                      <tr>
                                        <td align="left" style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top">
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="images/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="images/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                        </td>
                                      </tr>
                                    </tbody>
                                  </table>
                                  <!--[if (gte mso 9)|(IE)]></td></tr></table><![endif]-->
                                </td>
                              </tr>
                              <tr>
                                <td height="10" style="height: 10px; font-size: 0; line-height: 0; vertical-align: top;" valign="top">&nbsp;</td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top">
                                  <a href="https://api.hypremium.com/static/static/contracts/privacy_policy_text" style="text-decoration: none; color: #ffffff">Privacy Policy</a>
                                  <span>&nbsp;&nbsp;</span>
                                  <a href="https://api.hypremium.com/static/static/contracts/terms_of_service_text" style="text-decoration: none; color: #ffffff">Terms</a>
                                </td>
                              </tr>
                            </tbody>
                          </table>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- END MODULE: Footer 4 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </tbody>
          </table>
          <!--[if (gte mso 9)|(IE)]>
      </td></tr></table>
      <![endif]-->
        </td>
      </tr>
    </tbody>
  </table>
</body>
</html>`
)
