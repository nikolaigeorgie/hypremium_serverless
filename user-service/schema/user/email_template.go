package user

var (
	WelcomeUser = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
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
      .pc-header-box-s6 .pc-header-box-in {
        padding: 29px 16px 26px !important
      }
      .pc-footer-row-s2 .pc-footer-row-col,
      .pc-header-logo-s1,
      .pc-header-nav-s1 {
        width: 100%% !important
      }
      .pc-header-cta-s4 {
        text-align: center !important
      }
      .pc-header-cta-s4 .pc-header-cta-col {
        max-width: 100%% !important
      }
      .pc-header-cta-s4 .pc-header-cta-acs,
      .pc-header-cta-s4 .pc-header-cta-icon,
      .pc-header-cta-s4 .pc-header-cta-img {
        Margin: 0 auto !important
      }
      .pc-header-cta-s4 .pc-header-cta-text br,
      .pc-header-cta-s4 .pc-header-cta-title br {
        display: none !important
      }
      .pc-cta-box-s3 .pc-cta-box-in {
        padding: 35px 30px 76px !important
      }
      .pc-features-box-s1 {
        padding: 35px 10px 15px !important
      }
      .pc-features-row-s1 .pc-features-row-col {
        max-width: 50%% !important
      }
      .pc-footer-box-s3 {
        padding-left: 30px !important;
        padding-right: 30px !important
      }
    }

    @media only screen and (max-width:525px) {
      .pc-header-box-s6 .pc-header-box-in {
        padding: 15px 6px 5px !important
      }
      .pc-spacing.pc-m-header-7 {
        font-size: 22px !important;
        height: 22px !important;
        line-height: 22px !important
      }
      .pc-cta-text br,
      .pc-cta-title br,
      .pc-footer-text-s2 br,
      .pc-header-cta-text br,
      .pc-header-cta-title br {
        display: none !important
      }
      .pc-cta-box-s3 .pc-cta-box-in {
        padding: 25px 20px !important
      }
      .pc-cta-s1 .pc-cta-title {
        font-size: 24px !important;
        line-height: 1.42 !important
      }
      .pc-features-box-s1 {
        padding: 25px 0 5px !important
      }
      .pc-features-row-s1 .pc-features-row-col {
        max-width: 100%% !important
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
                <td align="left" style="vertical-align: top; padding: 0 10px;" valign="top"> <span class="preheader" style="color: transparent; display: none; height: 0; max-height: 0; max-width: 0; opacity: 0; overflow: hidden; mso-hide: all; visibility: hidden; width: 0;">Welcome to Hypremium. </span>
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td style="vertical-align: top; padding: 0; height: 20px; font-size: 20px; line-height: 20px;" valign="top">&nbsp;</td>
                      </tr>
                    </tbody>
                  </table>
                  <!-- START MODULE: Header 7 -->
                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                    <tbody>
                      <tr>
                        <td class="pc-header-box-s6 pc-m-header-7" style="vertical-align: top; background-color: #1B1B1B; background-position: top center; background-size: cover; width: 600px; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1); background-image: url('https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/blacktexturefirst-wem.png')" width="600" valign="top" bgcolor="#1B1B1B" background="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/blacktexturefirst-wem.png">
                          <!--[if gte mso 9]>
            <v:rect xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false" style="width:600px;height:547px;">
                <v:fill type="frame" src="" color="#1B1B1B"></v:fill>
                <v:textbox inset="26px,29px,26px,26px">
                    <div>
            <![endif]-->
                          <div class="pc-header-box-in" style="padding: 29px 26px 26px;">
                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                              <tbody>
                                <tr>
                                  <td style="vertical-align: top" valign="top">
                                    <!--[if (gte mso 9)|(IE)]>
                            <table width="100%%" border="0" cellspacing="0" cellpadding="0">
                                <tr>
                                    <td width="248" valign="top">
                            <![endif]-->
                                    <table class="pc-header-logo-s1" align="left" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 150px;" width="150">
                                      <tbody>
                                        <tr>
                                          <td style="vertical-align: top; padding: 10px;" valign="top"> <a href="https://www.hypremium.com/" style="text-decoration: none;">
                                            <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/email-hypremium-white-logo-opk.png" width="130" height="" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; Margin: 0 auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; font-weight: 700; color: #ffffff;">
                                        </a> </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                    <!--[if (gte mso 9)|(IE)]>
                            </td>
                            <td width="300" valign="top" align="right" style="text-align:right;">
                            <![endif]-->
                                    <table class="pc-header-nav-s1" align="right" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                      <tbody>
                                        <tr>
                                          <td class="pc-fb-font" style="vertical-align: top; padding: 9px 10px 10px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 20px; line-height: 1; text-align: center;" align="center" valign="top"> </td>
                                        </tr>
                                      </tbody>
                                    </table>
                                    <!--[if (gte mso 9)|(IE)]>
                            </td></tr></table>
                            <![endif]-->
                                  </td>
                                </tr>
                                <tr>
                                  <td class="pc-spacing pc-m-header-7" style="vertical-align: top; height: 41px; line-height: 41px; font-size: 41px;" valign="top">&nbsp;</td>
                                </tr>
                                <tr>
                                  <td class="pc-header-cta-s4" style="vertical-align: top; font-size: 0;" valign="top">
                                    <!--[if (gte mso 9)|(IE)]>
                            <table width="334" border="0" cellspacing="0" cellpadding="0">
                                <tr>
                                    <td width="50%%" valign="top">
                            <![endif]-->
                                    <div class="pc-header-cta-col" style="display: inline-block; width: 100%%; max-width: 334px; vertical-align: top;">
                                      <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                        <tbody>
                                          <tr>
                                            <td style="vertical-align: top; padding: 20px 7px;" valign="top">
                                              <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                <tbody>
                                                  <tr>
                                                    <td style="padding: 0 7px; vertical-align: top;" valign="top"> <img class="pc-header-cta-icon" src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/app-icon-with-white-glow--1ga.png" width="80" height="80" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff;"> </td>
                                                  </tr>
                                                  <tr>
                                                    <td class="pc-header-cta-title pc-fb-font" valign="top" style="vertical-align: top; padding: 14px 7px 0 7px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 24px; font-weight: bold; line-height: 1.42; letter-spacing: -0.4px; color: #ffffff;">Welcome, <br>%v</td>
                                                  </tr>
                                                  <tr>
                                                    <td class="pc-header-cta-text pc-fb-font" valign="top" style="vertical-align: top; padding: 10px 7px 0 7px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; letter-spacing: -0.2px; color: #ffffff;">Hypremium connects buyers and sellers with the products they love, using a platform they can trust.</td>
                                                  </tr>
                                                  <tr>
                                                    <td valign="top" style="vertical-align: top; height: 35px; line-height: 35px; font-size: 35px;">&nbsp;</td>
                                                  </tr>
                                                  <tr>
                                                    <td valign="top" style="vertical-align: top">
                                                      <table class="pc-header-cta-acs" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt;">
                                                        <tbody>
                                                          <tr>
                                                            <td valign="top" style="vertical-align: top; padding: 5px 7px; text-align: center" align="center"><a href="http://example.com" style="text-decoration: none;">
                                                                                    <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/button-app-store-dark.png" width="127" height="52" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; height: auto; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff; max-width: 100%%; display: block;">
                                                                                </a></td>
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
                                    <!--[if (gte mso 9)|(IE)]>
                            </td>
                            <td width="214" valign="top">
                            <![endif]-->
                                    <div class="pc-header-cta-col" style="display: inline-block; width: 100%%; vertical-align: top; max-width: 214px;">
                                      <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                        <tbody>
                                          <tr>
                                            <td style="vertical-align: top; padding: 20px 14px;" valign="top"> <img class="pc-header-cta-img" src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/yo-im-xfp.png" width="215" height="348" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff; max-width: 100%%; height: auto;"> </td>
                                          </tr>
                                        </tbody>
                                      </table>
                                    </div>
                                    <!--[if (gte mso 9)|(IE)]>
                            </td></tr></table>
                            <![endif]-->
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
                  <!-- END MODULE: Header 7 -->
                  <!-- START MODULE: Call to action 3 -->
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
                        <td class="pc-cta-box-s3" style="vertical-align: top; background-position: center; background-size: cover; background-color: #000000; width: 600px; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" width="600" valign="top" bgcolor="#000000">
                          <!--[if gte mso 9]>
            <v:rect xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false" style="width:600px;height:470px;">
                <v:fill type="frame" src="" color="#1B1B1B"></v:fill>
                <v:textbox inset="40px,42px,40px,96px">
                    <div>
            <![endif]-->
                          <div class="pc-cta-box-in" style="padding: 42px 40px 96px;">
                            <table class="pc-cta-s1" border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                              <tbody>
                                <tr>
                                  <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 500; line-height: 1.43; color: #edecec; text-align: center" valign="top" align="center"></td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top; height: 12px; font-size: 12px; line-height: 12px;" valign="top">&nbsp;</td>
                                </tr>
                                <tr>
                                  <td class="pc-cta-title pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 36px; font-weight: 900; line-height: 1.28; letter-spacing: -0.6px; color: #ffffff; text-align: center;" valign="top" align="center"> Click Here to See <br>How it Works </td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top; height: 40px; line-height: 40px; font-size: 40px;" valign="top">&nbsp;</td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top; text-align: center;" valign="top" align="center"> <a href="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/4k+White+Version+no+sound.mp4" style="text-decoration: none;">
                                <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/cta-3-image-1.png" width="85" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff; Margin: 0 auto;" height="85">
                            </a> </td>
                                </tr>
                                <tr>
                                  <td style="vertical-align: top; height: 40px; line-height: 40px; font-size: 40px;" valign="top">&nbsp;</td>
                                </tr>
                                <tr>
                                  <td class="pc-cta-text pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; color: #ffffff; text-align: center;" valign="top" align="center"><br><br>Get familiar with our exclusive platform guaranteeing authentic items you love.</td>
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
                  <!-- END MODULE: Call to action 3 -->
                  <!-- START MODULE: Feature 1 -->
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
                        <td class="pc-features-box-s1" style="vertical-align: top; padding: 40px 20px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
                          <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                            <tbody>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 24px; font-weight: 700; line-height: 1.42; letter-spacing: -0.4px; color: #ffffff; padding: 0 20px" valign="top">Get Started.</td>
                              </tr>
                              <tr>
                                <td style="vertical-align: top;" valign="top">
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
                                      </tr>
                                    </tbody>
                                  </table>
                                </td>
                              </tr>
                              <tr>
                                <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 300; line-height: 1.56; letter-spacing: -0.2px; color: #ffffff; padding: 0 20px" valign="top">Explore thousands of listings from brands you love. Buy &amp; Sell items securely within seconds.&nbsp;</td>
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
                                <td>
                                  <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                    <tbody>
                                      <tr>
                                        <td class="pc-features-row-s1" style="vertical-align: top; font-size: 0;" valign="top">
                                          <!--[if (gte mso 9)|(IE)]>
                                    <table width="100%%" border="0" cellspacing="0" cellpadding="0">
                                        <tr>
                                            <td width="33%%" valign="top">
                                    <![endif]-->
                                          <div class="pc-features-row-col" style="display: inline-block; width: 100%%; max-width: 186px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/curated1-min_no-refl-a0l.png" width="40" height="56" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #1B1B1B;"> </td>
                                                        </tr>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top">
                                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                              <tbody>
                                                                <tr>
                                                                  <td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
                                                                </tr>
                                                              </tbody>
                                                            </table>
                                                          </td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #d8d8d8" valign="top">Listings</td>
                                                        </tr>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top">
                                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                              <tbody>
                                                                <tr>
                                                                  <td style="vertical-align: top; height: 6px; font-size: 6px; line-height: 6px;" valign="top">&nbsp;</td>
                                                                </tr>
                                                              </tbody>
                                                            </table>
                                                          </td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 300; line-height: 1.43; letter-spacing: -0.2px; color: #9b9b9b" valign="top">List your items within seconds.</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]>
                                    </td>
                                    <td width="33%%" valign="top">
                                    <![endif]-->
                                          <div class="pc-features-row-col" style="display: inline-block; width: 100%%; max-width: 186px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/exclusive-min_no-refl-zsw.png" width="56" height="55" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #1B1B1B;"> </td>
                                                        </tr>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top">
                                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                              <tbody>
                                                                <tr>
                                                                  <td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
                                                                </tr>
                                                              </tbody>
                                                            </table>
                                                          </td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #d8d8d8" valign="top">Verified</td>
                                                        </tr>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top">
                                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                              <tbody>
                                                                <tr>
                                                                  <td style="vertical-align: top; height: 6px; font-size: 6px; line-height: 6px;" valign="top">&nbsp;</td>
                                                                </tr>
                                                              </tbody>
                                                            </table>
                                                          </td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 300; line-height: 1.43; letter-spacing: -0.2px; color: #9B9B9B;" valign="top">SSL Encrypted Transactions.</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]>
                                    </td>
                                    <td width="33%%" valign="top">
                                    <![endif]-->
                                          <div class="pc-features-row-col" style="display: inline-block; width: 100%%; max-width: 186px; vertical-align: top;">
                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                              <tbody>
                                                <tr>
                                                  <td style="vertical-align: top; padding: 20px;" valign="top">
                                                    <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                      <tbody>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top"> <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/shipping1-min_no-refl-472.png" width="57" height="55" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; display: block; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #1B1B1B;"> </td>
                                                        </tr>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top">
                                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                              <tbody>
                                                                <tr>
                                                                  <td style="vertical-align: top; height: 10px; font-size: 10px; line-height: 10px;" valign="top">&nbsp;</td>
                                                                </tr>
                                                              </tbody>
                                                            </table>
                                                          </td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 18px; font-weight: 500; line-height: 1.33; letter-spacing: -0.2px; color: #d8d8d8" valign="top">Insight</td>
                                                        </tr>
                                                        <tr>
                                                          <td style="vertical-align: top;" valign="top">
                                                            <table border="0" cellpadding="0" cellspacing="0" style="mso-table-lspace: 0pt; mso-table-rspace: 0pt; width: 100%%;" width="100%%">
                                                              <tbody>
                                                                <tr>
                                                                  <td style="vertical-align: top; height: 6px; font-size: 6px; line-height: 6px;" valign="top">&nbsp;</td>
                                                                </tr>
                                                              </tbody>
                                                            </table>
                                                          </td>
                                                        </tr>
                                                        <tr>
                                                          <td class="pc-fb-font" style="vertical-align: top; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; font-weight: 300; line-height: 1.43; letter-spacing: -0.2px; color: #9B9B9B;" valign="top">Live Tracking &amp; Analytics.</td>
                                                        </tr>
                                                      </tbody>
                                                    </table>
                                                  </td>
                                                </tr>
                                              </tbody>
                                            </table>
                                          </div>
                                          <!--[if (gte mso 9)|(IE)]>
                                    </td></tr></table>
                                    <![endif]-->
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
                  <!-- END MODULE: Feature 1 -->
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
                        <td class="pc-footer-box-s3" style="vertical-align: top; padding: 31px 40px 39px; background-color: #000000; border-radius: 8px; box-shadow: 0 2px 4px 0 rgba(0, 0, 0, 0.1)" valign="top" bgcolor="#000000">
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
                                        <td style="vertical-align: top; line-height: 1.3; font-size: 20px; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; padding: 4px 0 10px; text-align: left;" valign="top" align="left"> <a style="text-decoration: none;" href="https://twitter.com/hypremium?lang=en">
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/twitter-white.png" width="16" height="14" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
                                    </a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none;" href="https://www.instagram.com/hypremium/?hl=en">
                                        <img src="https://s3-us-west-2.amazonaws.com/hypremium-static/images/user-accepted-buyer/instagram-white.png" width="16" height="15" alt="" style="border: 0; line-height: 100%%; outline: 0; -ms-interpolation-mode: bicubic; font-size: 14px; color: #ffffff;">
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
                                <td class="pc-fb-font" style="vertical-align: top; line-height: 1.43; font-family: 'Fira Sans', Helvetica, Arial, sans-serif; font-size: 14px; color: #ffffff" valign="top"> <a style="text-decoration: none; color: #ffffff" href="https://api.hypremium.com/static/static/contracts/privacy_policy_text">Privacy Policy</a> <span>&nbsp;&nbsp;</span> <a style="text-decoration: none; color: #ffffff" href=" https://api.hypremium.com/static/static/contracts/terms_of_service_text">Terms</a> </td>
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
