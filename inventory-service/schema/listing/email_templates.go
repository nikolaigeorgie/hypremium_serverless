package listing

var (
	listingExpired = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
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
                        <td class="pc-header-box-s3" style="vertical-align: top; background-color: #ffffff; background-position: top center; background-size: cover; width: 600px; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" width="600" valign="top" bgcolor="#ffffff">
                          <!--[if gte mso 9]>
            <v:rect xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false" style="width:600px;height:784px">
                <v:fill type="frame" src="" color="#1B1B1B"></v:fill>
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
                                            <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-timeout/email-logo-black-fhy.png" width="130" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; Margin: 0 auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 700; color: #ffffff;">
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
                                                  <td class="pc-header-cta-title pc-fb-font;color:yes" style="vertical-align: top; padding: 12px 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 800; line-height: 1.28; letter-spacing: -0.6px; color: #000000" valign="top" align="center">Your listing has timed out.</td>
                                                </tr>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 30px 0 0 0; text-align: center;" valign="top" align="center"> <img src="%v" width="285" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; color: #ffffff; max-width: 100%%; height: auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; Margin: 0 auto;"> </td>
                                                </tr>
                                                <tr>
                                                  <td class="pc-header-cta-text pc-fb-font" style="vertical-align: top; padding: 30px 0 0 0; text-align: center; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; letter-spacing: -0.2px; color: #9b9b9b" valign="top" align="center">The %v that you listed has expired after 60 days. Log into Hypremium. and go to your drafts if you wish to re-list this item and try again.</td>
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
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-timeout/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
                                    </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none;" href="https://www.instagram.com/hypremium/">
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-timeout/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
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
	listingAuthenticated = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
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
                                          <a href="http://hypremium.com" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-authenticated/email-logo-black-790.png" width="130" height="22" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 500; color: #1B1B1B;"></a>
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
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-authenticated/twitter-dark.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-authenticated/instagram-dark.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; color: #1B1B1B;"></a>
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
                                <td class="pc-fb-font" style="line-height: 1.429; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; color: #4a4a4a; padding: 0 20px; vertical-align: top" valign="top">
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
                                <td class="pc-sm-fs-18 pc-xs-fs-16 pc-fb-font" style="font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1.5; letter-spacing: -0.2px; color: #9B9B9B; vertical-align: top; padding: 0 20px; vertical-align: top;" valign="top">Congratulations. Your %v listing has been authenticated. Please allow up to 7-10 business days for this transfer to complete.<br><br>You will receive an email once the funds have been transferred successfully.</td>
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
                                          <!--[if (gte mso 9)|(IE)]></td><td width="280" style="vertical-align:top" valign="top"><![endif]-->
                                          <div class="pc-sm-mw-100pc" style="display: inline-block; max-width: 280px; width: 100%%; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 10px 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" role="presentation" style="width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; border-bottom: 1px solid #E5E5E5; padding: 0 0 10px; letter-spacing: -0.2px; line-height: 1.625; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; color: #151515;" valign="top">Sale Price </td>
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
                                                <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-authenticated/app-icon-with-white-glow--cku.png" alt="" style="border: 0; text-decoration: none; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; width: 30px;" width="30" height="30"> </td>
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
                                          <a href="https://twitter.com/hypremium" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-authenticated/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
                                          <span>&nbsp;&nbsp;</span>
                                          <a href="https://www.instagram.com/hypremium/" style="text-decoration: none;"><img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/listing-authenticated/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;"></a>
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
