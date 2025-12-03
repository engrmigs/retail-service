package helpers

import (
	prj "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/project"
)

func GetProjectLogo(p prj.Project) string {
	if p.LogoUrl == "" {
		return "https://au-pos.oss-ap-southeast-6.aliyuncs.com/ateon_a.png"
	}

	return p.LogoUrl
}

func GetParams(p prj.Project) map[string]string {
	// TODO: check project settings and change values

	return map[string]string{
		"logo":          GetProjectLogo(p),
		"logoAltText":   "Ateon",
		"note":          "",
		"bgColor":       "#ffffff",
		"textColor":     "#153643",
		"footerBgColor": "#373737",
		"footerNote":    "<p>You are receiving this email because you<br>signed up for Ateon</p><p>If you did not personally sign up, please email <a name=\"ateonEmail\" style=\"color:white;\">info@ateon.techh</a><br> to remove your account.</p>",
		"facebook":      GetFacebook("https://fb.com/vessellph"),
		"instagram":     GetInstagram("https://www.instagram.com/vessellph/"),
		"linkedin":      GetLinkedIn("https://www.linkedin.com/showcase/vessellph"),
		"youtube":       GetYoutube("https://www.youtube.com/channel/UCnewL5gly65uqoYOXFkKVfg/featured?view_as=subscriber"),
		"twitter":       GetTwitter("https://www.linkedin.com/showcase/vessellph"),
		"copyrightNote": "Copyright &copy; 2025 Ateon. All Rights Reserved.",
	}
}

func GetFacebook(link string) string {
	if link != "" {
		link = "<td style=\"color: #ffffff;margin: 0 20px;\" class=\"facebook\"> <a href=\"" + link + "\" target=\"_blank\"><img src=\"https://i.ibb.co/SN3dSF0/facebook-talktous.png\"> </a> </td>"
	}
	return link
}

func GetInstagram(link string) string {
	if link != "" {
		link = "<td style=\"color: #ffffff;margin: 0 20px;\" class=\"instagram\"> <a href=\"" + link + "\" target=\"_blank\"><img src=\"https://i.ibb.co/mFJfS6w/instagram.png\"> </a> </td>"
	}
	return link
}

func GetTwitter(link string) string {
	if link != "" {
		link = "<td style=\"color: #ffffff;margin: 0 20px;\" class=\"twitter\"> <a href=\"" + link + "\" target=\"_blank\"><img src=\"https://i.ibb.co/DDC5vjX/twitter.png\"> </a> </td>"
	}
	return link
}

func GetYoutube(link string) string {
	if link != "" {
		link = "<td style=\"color: #ffffff;margin: 0 20px;\" class=\"youtube\"> <a href=\"" + link + "\" target=\"_blank\"><img src=\"https://i.ibb.co/DDC5vjX/youtube.png\"> </a> </td>"
	}
	return link
}

func GetLinkedIn(link string) string {
	if link != "" {
		link = "<td style=\"color: #ffffff;margin: 0 20px;\" class=\"linkedin\"> <a href=\"" + link + "\" target=\"_blank\"><img src=\"https://i.ibb.co/7vLw4D4/linkedin.png\"> </a> </td>"
	}
	return link
}
