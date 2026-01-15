package model

//https://github.com/lipis/flag-icons

type Locale struct {
	ShortName string `json:"short_name" binding:"required"`
	Name      string `json:"name"       binding:"required"`
	Icon      string `json:"icon"       binding:"required"`
}

var (
	Locales = []Locale{
		{
			ShortName: "ar",
			Name:      "Arabic",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" version=\"1.0\" width=\"900\" height=\"600\">\n\t<rect width=\"900\" height=\"200\" fill=\"#000\"/>\n\t<rect y=\"200\" width=\"900\" height=\"200\" fill=\"#007a3d\"/>\n\t<rect y=\"400\" width=\"900\" height=\"200\" fill=\"#fff\"/>\n\t<path d=\"M 0,0 L 300,300 L 0,600 z\" fill=\"#ce1126\"/>\n</svg>",
		}, {
			ShortName: "zh-cn",
			Name:      "Chinese (simplified)",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 513 342\"><path fill=\"#D80027\" d=\"M0 0h513v342H0z\"/><g fill=\"#FFDA44\"><path d=\"m226.8 239.2-9.7-15.6-17.9 4.4 11.9-14.1-9.7-15.6 17.1 6.9 11.8-14.1-1.3 18.4 17.1 6.9-17.9 4.4zM290.6 82l-10.1 15.4 11.6 14.3-17.7-4.8-10.1 15.5-1-18.4-17.7-4.8 17.2-6.6-1-18.4 11.6 14.3zM236.2 25.4l-2 18.3 16.8 7.6-18 3.8-2 18.3-9.2-16-17.9 3.8 12.3-13.7-9.2-15.9 16.8 7.5zM292.8 161.8l-14.9 10.9 5.8 17.5-14.9-10.8-14.9 11 5.6-17.6-14.9-10.7 18.4-.1 5.6-17.6 5.8 17.5zM115 46.3l17.3 53.5h56.2l-45.4 32.9 17.3 53.5-45.4-33-45.5 33 17.4-53.5-45.5-32.9h56.3z\"/></g></svg>",
		}, {
			ShortName: "zh-tw",
			Name:      "Chinese (traditional)",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 513 342\"><path fill=\"#D80027\" d=\"M0 0h513v342H0z\"/><g fill=\"#FFDA44\"><path d=\"m226.8 239.2-9.7-15.6-17.9 4.4 11.9-14.1-9.7-15.6 17.1 6.9 11.8-14.1-1.3 18.4 17.1 6.9-17.9 4.4zM290.6 82l-10.1 15.4 11.6 14.3-17.7-4.8-10.1 15.5-1-18.4-17.7-4.8 17.2-6.6-1-18.4 11.6 14.3zM236.2 25.4l-2 18.3 16.8 7.6-18 3.8-2 18.3-9.2-16-17.9 3.8 12.3-13.7-9.2-15.9 16.8 7.5zM292.8 161.8l-14.9 10.9 5.8 17.5-14.9-10.8-14.9 11 5.6-17.6-14.9-10.7 18.4-.1 5.6-17.6 5.8 17.5zM115 46.3l17.3 53.5h56.2l-45.4 32.9 17.3 53.5-45.4-33-45.5 33 17.4-53.5-45.5-32.9h56.3z\"/></g></svg>",
		}, {
			ShortName: "hr",
			Name:      "Croatian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 513 342\"><path fill=\"#FFF\" d=\"M0 0h513v342H0z\"/><path fill=\"#D80027\" d=\"M0 0h513v114H0z\"/><path fill=\"#0052B4\" d=\"M0 228h513v114H0z\"/><g fill=\"#338AF3\"><path d=\"M309.3 113.2v-44l17.5-14.4 17.7 14.4v44zM203.7 113.2v-44l-17.3-14.4-17.9 14.4v44zM238.9 113.2v-44l17.6-14.4 17.6 14.4v44z\"/></g><g fill=\"#0052B4\"><path d=\"M309.3 113.2h-35.2v-44l17.5-14.4 17.7 14.4zM238.9 113.2h-35.2v-44l17.5-14.4 17.7 14.4z\"/></g><path stroke=\"#D80027\" fill=\"#FFF\" d=\"M168.5 113.2v101.9c0 24.3 14.4 46.2 35.4 59.4 21.3 13.4 42.1 14.7 52.6 14.7s31.4-1.7 52.6-14.8c21-13 35.4-35.1 35.4-59.3V113.2h-176z\"/><g fill=\"#D80027\"><path d=\"M168.5 113.2h35.2v35.2h-35.2zM238.9 113.2h35.2v35.2h-35.2zM309.3 113.2h35.2v35.2h-35.2zM203.7 148.4h35.2v35.2h-35.2zM274.1 148.4h35.2v35.2h-35.2zM168.5 183.6h35.2v35.2h-35.2zM203.7 218.8h35.2V254h-35.2zM238.9 183.6h35.2v35.2h-35.2zM309.3 183.6h35.2v35.2h-35.2zM274.1 218.8h35.2V254h-35.2zM309.3 274.3c8.6-5.4 16.2-12.3 22-20.3h-22v20.3zM181.7 254c5.8 8 13.3 14.9 22 20.4V254h-22zM238.9 254v33.7c7.2 1.2 13.3 1.5 17.6 1.5 4.3 0 10.4-.3 17.6-1.6V254h-35.2z\"/></g></svg>",
		}, {
			ShortName: "cs",
			Name:      "Czech",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#11457e\" d=\"M0 85.337h512v341.326H0z\"/><path fill=\"#d7141a\" d=\"M512 256v170.663H0L215.185 256z\"/><path fill=\"#FFF\" d=\"M512 85.337V256H215.185L0 85.337z\"/></svg>",
		}, {
			ShortName: "da",
			Name:      "Danish",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" id=\"flag-icon-css-dk\" width=\"640\" height=\"480\"><path fill=\"#c8102e\" d=\"M0 0h640.1v480H0z\"/><path fill=\"#fff\" d=\"M205.7 0h68.6v480h-68.6z\"/><path fill=\"#fff\" d=\"M0 205.7h640.1v68.6H0z\"/>\n </svg>",
		}, {
			ShortName: "nl",
			Name:      "Dutch",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.5 513 342\"><path fill=\"#FFF\" d=\"M0 85.5h513v342H0z\"/><path fill=\"#cd1f2a\" d=\"M0 85.5h513v114H0z\"/><path fill=\"#1d4185\" d=\"M0 312h513v114H0z\"/></svg>",
		}, {
			ShortName: "en",
			Name:      "English",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.333h512V426.67H0z\"/><path fill=\"#D80027\" d=\"M288 85.33h-64v138.666H0v64h224v138.666h64V287.996h224v-64H288z\"/><g fill=\"#0052B4\"><path d=\"M393.785 315.358 512 381.034v-65.676zM311.652 315.358 512 426.662v-31.474l-143.693-79.83zM458.634 426.662l-146.982-81.664v81.664z\"/></g><path fill=\"#FFF\" d=\"M311.652 315.358 512 426.662v-31.474l-143.693-79.83z\"/><path fill=\"#D80027\" d=\"M311.652 315.358 512 426.662v-31.474l-143.693-79.83z\"/><g fill=\"#0052B4\"><path d=\"M90.341 315.356 0 365.546v-50.19zM200.348 329.51v97.151H25.491z\"/></g><path fill=\"#D80027\" d=\"M143.693 315.358 0 395.188v31.474l200.348-111.304z\"/><g fill=\"#0052B4\"><path d=\"M118.215 196.634 0 130.958v65.676zM200.348 196.634 0 85.33v31.474l143.693 79.83zM53.366 85.33l146.982 81.664V85.33z\"/></g><path fill=\"#FFF\" d=\"M200.348 196.634 0 85.33v31.474l143.693 79.83z\"/><path fill=\"#D80027\" d=\"M200.348 196.634 0 85.33v31.474l143.693 79.83z\"/><g fill=\"#0052B4\"><path d=\"M421.659 196.636 512 146.446v50.19zM311.652 182.482V85.331h174.857z\"/></g><path fill=\"#D80027\" d=\"M368.307 196.634 512 116.804V85.33L311.652 196.634z\"/></svg>",
		}, {
			ShortName: "fi",
			Name:      "Finnish",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" height=\"480\" width=\"640\" version=\"1\"><path fill=\"#fff\" d=\"M0 0h640v480H0z\"/><path fill=\"#003580\" d=\"M0 174.545h640v130.909H0z\"/><path fill=\"#003580\" d=\"M175.455 0h130.909v480H175.455z\"/>",
		}, {
			ShortName: "fr",
			Name:      "French",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.331h512v341.337H0z\"/><path fill=\"#0052B4\" d=\"M0 85.331h170.663v341.337H0z\"/><path fill=\"#D80027\" d=\"M341.337 85.331H512v341.337H341.337z\"/></svg>",
		}, {
			ShortName: "de",
			Name:      "German",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#D80027\" d=\"M0 85.331h512v341.337H0z\"/><path d=\"M0 85.331h512v113.775H0z\"/><path fill=\"#FFDA44\" d=\"M0 312.882h512v113.775H0z\"/></svg>",
		}, {
			ShortName: "el",
			Name:      "Greek",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" id=\"flag-icon-css-gr\" viewBox=\"0 0 640 480\"><defs>  <clipPath>    <path fill-opacity=\".7\" d=\"M0 0h120v90H0z\"/>  </clipPath></defs><path fill=\"#005bae\" fill-opacity=\"1\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 0h640v53.3H0z\"/><path fill=\"#fff\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 53.3h640v53.4H0z\"/><path fill=\"#005bae\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 106.7h640V160H0z\"/><path fill=\"#fff\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 160h640v53.3H0z\"/><path fill=\"#005bae\" fill-opacity=\"1\" stroke-width=\".9\" d=\"M0 0h266.7v266.7H0z\"/><path fill=\"#005bae\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 213.3h640v53.4H0z\"/><path fill=\"#fff\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 266.7h640V320H0z\"/><path fill=\"#005bae\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 320h640v53.3H0z\"/><path fill=\"#fff\" fill-rule=\"evenodd\" stroke-width=\"6.7\" d=\"M0 373.3h640v53.4H0z\"/><g fill=\"#fff\" fill-rule=\"evenodd\" stroke-width=\"1.3\" transform=\"scale(5.33333)\">  <path d=\"M20 0h10v50H20z\"/>  <path d=\"M0 20h50v10H0z\"/></g><path fill=\"#005bae\" fill-opacity=\"1\" stroke-width=\".6\" d=\"M0 426.7h640V480H0z\"/>\n </svg>",
		}, {
			ShortName: "he",
			Name:      "Hebrew",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 513 342\"><path fill=\"#FFF\" d=\"M0 0h513v342H0z\"/><g fill=\"#2E52B2\"><path d=\"M340.6 122.4h-56.1l-28-48.6-28 48.6h-56.1l28 48.6-28 48.6h56.1l28 48.6 28-48.6h56.1l-28-48.6 28-48.6zM293.2 171 276 204.2h-38.9L219.8 171l17.2-33.2h38.9l17.3 33.2zm-36.7-71.8 11.9 23.3h-23.9l12-23.3zm-58.3 38.6h23.9l-10.8 21-13.1-21zm0 66.4 13-22.1 11.9 22.1h-24.9zm58.3 37.5-11.9-22.1h23.9l-12 22.1zm59.4-37.5h-25l11.9-22.1 13.1 22.1zm-26.1-66.4h26.1l-13 22.1-13.1-22.1zM0 21.3h512V64H0zM0 277.3h512V320H0z\"/></g></svg>",
		}, {
			ShortName: "hi",
			Name:      "Hindi",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 513 342\"><path fill=\"#181A93\" d=\"M17.3 0h478.4v342H17.3V0z\"/><path fill=\"#FFA44A\" d=\"M0 0h513v114H0V0z\"/><path fill=\"#1A9F0B\" d=\"M0 228h513v114H0V228z\"/><path fill=\"#FFF\" d=\"M0 114h513v114H0V114z\"/><circle fill=\"#FFF\" cx=\"256.5\" cy=\"171\" r=\"34.2\"/><path fill=\"#181A93\" d=\"M256.5 216.6c-25.1 0-45.6-20.5-45.6-45.6s20.5-45.6 45.6-45.6 45.6 20.5 45.6 45.6-20.5 45.6-45.6 45.6zm0-11.4c18.2 0 34.2-16 34.2-34.2s-15.9-34.2-34.2-34.2-34.2 16-34.2 34.2 16 34.2 34.2 34.2z\"/><circle fill=\"#181A93\" cx=\"256.5\" cy=\"171\" r=\"22.8\"/></svg>",
		}, {
			ShortName: "hu",
			Name:      "Hungarian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.337h512v341.326H0z\"/><path fill=\"#D80027\" d=\"M0 85.337h512v113.775H0z\"/><path fill=\"#6DA544\" d=\"M0 312.888h512v113.775H0z\"/></svg>",
		}, {
			ShortName: "id",
			Name:      "Indonesian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.333h512v341.333H0z\"/><path fill=\"#E00\" d=\"M0 85.333h512V256H0z\"/></svg>",
		}, {
			ShortName: "it",
			Name:      "Italian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M341.334 85.33H0v341.332h512V85.33z\"/><path fill=\"#6DA544\" d=\"M0 85.333h170.663V426.67H0z\"/><path fill=\"#D80027\" d=\"M341.337 85.333H512V426.67H341.337z\"/></svg>",
		}, {
			ShortName: "ja",
			Name:      "Japanese",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.331h512v341.337H0z\"/><circle fill=\"#D80027\" cx=\"256\" cy=\"255.994\" r=\"96\"/></svg>",
		}, {
			ShortName: "ko",
			Name:      "Korean",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 600\"><path fill=\"#FFF\" d=\"M0 0h900v600H0z\"/><g transform=\"rotate(-56.31)\"><g stroke=\"#000\" stroke-width=\"25\"><path d=\"M-75 228.3H75m-150 37.5H75m-150 37.5H75M-75 778.3H75m-150 37.5H75m-150 37.5H75\"/></g><path stroke=\"#FFF\" stroke-width=\"12.5\" d=\"M0 753.3v125\"/><circle fill=\"#ca163a\" cy=\"540.8\" r=\"150\"/><path fill=\"#0e4896\" d=\"M0 390.8c-41.4 0-75 33.6-75 75s33.6 75 75 75 75 33.6 75 75-33.6 75-75 75c-82.8 0-150-67.2-150-150s67.2-150 150-150z\"/></g><g stroke=\"#000\" stroke-width=\"25\"><path d=\"m231.56 535.73-83.205-124.808M262.76 514.928l-83.205-124.807m114.407 104.006-83.205-124.808M689.187 230.644l-83.205-124.807M720.39 209.843 637.184 85.036m114.407 104.006L668.386 64.234\"/></g><path stroke=\"#FFF\" stroke-width=\"12.5\" d=\"m205.6 462.897 31.202-20.8m389.981-259.989 36.444-24.296m31.202-20.801 31.202-20.801\"/></svg>",
		}, {
			ShortName: "ms",
			Name:      "Malay",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 513 342\"><path fill=\"#FFF\" d=\"M0 0h513v342H0z\"/><g fill=\"#c00\"><path d=\"M0 0h513v24.4H0zM0 48.9h513v24.4H0zM0 97.7h513v24.4H0zM0 146.6h513V171H0zM0 195.4h513v24.4H0zM0 244.3h513v24.4H0zM0 293.1h513v24.4H0z\"/></g><path fill=\"#006\" d=\"M0 0h256.5v195.4H0z\"/><path d=\"M153.3 42.1C122.6 30.7 88.5 46.3 77.1 77s4.2 64.8 34.9 76.2c13.3 5 28 5 41.4 0-30.7 24.5-75.4 19.6-100-11.1s-19.6-75.4 11.1-100c26-20.7 62.9-20.7 88.8 0zm26.7 75-20.6 23.3 5.4-30.6-31-1.6 27.3-14.9L143 68l28.6 12 8.4-29.9 8.4 29.9L217 68l-18 25.4 27.3 14.9-31 1.6 5.4 30.6-20.7-23.4z\" fill=\"#fc0\"/></svg>",
		}, {
			ShortName: "no",
			Name:      "Norwegian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#D80027\" d=\"M0 85.334h512v341.337H0z\"/><path fill=\"#FFF\" d=\"M512 295.883H202.195v130.783H122.435V295.883H0V216.111h122.435V85.329H202.195v130.782H512V277.329z\"/><path fill=\"#2E52B2\" d=\"M512 234.666v42.663H183.652v149.337h-42.674V277.329H0v-42.663h140.978V85.329h42.674v149.337z\"/></svg>",
		}, {
			ShortName: "pl",
			Name:      "Polish",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><g fill=\"#FFF\"><path d=\"M0 85.337h512v341.326H0z\"/><path d=\"M0 85.337h512V256H0z\"/></g><path fill=\"#D80027\" d=\"M0 256h512v170.663H0z\"/></svg>",
		}, {
			ShortName: "pt",
			Name:      "Portuguese",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#D80027\" d=\"M0 85.337h512v341.326H0z\"/><path fill=\"#6DA544\" d=\"M196.641 85.337v341.326H0V85.337z\"/><circle fill=\"#FFDA44\" cx=\"196.641\" cy=\"256\" r=\"64\"/><path fill=\"#D80027\" d=\"M160.638 224v40.001c0 19.882 16.118 36 36 36s36-16.118 36-36V224h-72z\"/><path fill=\"#FFF\" d=\"M196.638 276c-6.617 0-12-5.383-12-12v-16h24.001v16c-.001 6.616-5.385 12-12.001 12z\"/></svg>",
		}, {
			ShortName: "ro",
			Name:      "Romanian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFDA44\" d=\"M0 85.331h512v341.326H0z\"/><path fill=\"#0052B4\" d=\"M0 85.331h170.663v341.337H0z\"/><path fill=\"#D80027\" d=\"M341.337 85.331H512v341.337H341.337z\"/></svg>",
		}, {
			ShortName: "ru",
			Name:      "Russian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.33v341.332h512V85.33z\"/><path fill=\"#0052B4\" d=\"M0 85.333h512V426.67H0z\"/><path fill=\"#FFF\" d=\"M0 85.333h512v113.775H0z\"/><path fill=\"#D80027\" d=\"M0 312.884h512v113.775H0z\"/></svg>",
		}, {
			ShortName: "es",
			Name:      "Spanish",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 22.5 15\"><path fill=\"#FFF\" d=\"M0 0h22.5v15H0V0z\"/><path fill=\"#D03433\" d=\"M0 0h22.5v4H0V0zm0 11h22.5v4H0v-4z\"/><path fill=\"#FBCA46\" d=\"M0 4h22.5v7H0V4z\"/><path fill=\"#FFF\" d=\"M7.8 7h1v.5h-1V7z\"/><path fill=\"#A41517\" d=\"M7.2 8.5c0 .3.3.5.6.5s.6-.2.6-.5L8.5 7H7.1l.1 1.5zM6.6 7c0-.3.2-.5.4-.5h1.5c.3 0 .5.2.5.4V7l-.1 1.5c-.1.6-.5 1-1.1 1-.6 0-1-.4-1.1-1L6.6 7z\"/><path fill=\"#A41517\" d=\"M6.8 7.5h2V8h-.5l-.5 1-.5-1h-.5v-.5zM5.3 6h1v3.5h-1V6zm4 0h1v3.5h-1V6zm-2.5-.5c0-.3.2-.5.5-.5h1c.3 0 .5.2.5.5v.2c0 .2-.1.3-.3.3H7c-.1 0-.2-.1-.2-.2v-.3z\"/></svg>",
		}, {
			ShortName: "sk",
			Name:      "Slovak",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.337h512v341.326H0z\"/><path fill=\"#0052B4\" d=\"M0 199.112h512v113.775H0z\"/><path fill=\"#D80027\" d=\"M0 312.888h512v113.775H0z\"/><path fill=\"#FFF\" d=\"M233.606 196.639v14.837c0 34.081-44.522 44.522-44.522 44.522s-44.522-10.44-44.522-44.522v-14.837l-.145-44.188 89.043-.266.146 44.454z\"/><path fill=\"#0052B4\" d=\"M233.606 196.639v14.837c0 34.081-44.522 44.522-44.522 44.522s-44.522-10.44-44.522-44.522v-14.837l-.145-44.188 89.043-.266.146 44.454z\"/><path fill=\"#FFF\" d=\"M233.606 196.639v14.837c0 34.081-44.522 44.522-44.522 44.522s-44.522-10.44-44.522-44.522v-14.837l14.848 14.837 29.674-22.261 29.685 22.261 14.837-14.837z\"/></svg>",
		}, {
			ShortName: "sv",
			Name:      "Swedish",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#0052B4\" d=\"M0 85.333h512V426.67H0z\"/><path fill=\"#FFDA44\" d=\"M192 85.33h-64v138.666H0v64h128v138.666h64V287.996h320v-64H192z\"/></svg>",
		}, {
			ShortName: "th",
			Name:      "Thai",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFF\" d=\"M0 85.334h512V426.66H0z\"/><path fill=\"#0052B4\" d=\"M0 194.056h512v123.882H0z\"/><g fill=\"#D80027\"><path d=\"M0 85.334h512v54.522H0zM0 372.143h512v54.522H0z\"/></g></svg>",
		}, {
			ShortName: "tr",
			Name:      "Turkish",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 513 342\"><path fill=\"#E30A17\" d=\"M0 0h513v342H0z\"/><path fill=\"#FFF\" d=\"M259.7 118.6c-13.1-9.5-29-14.6-45.3-14.5-40.8 0-73.8 30.8-73.8 68.9s33.1 68.9 73.8 68.9c17.1 0 32.9-5.4 45.3-14.5-30 38.6-85.7 45.6-124.3 15.5s-45.6-85.7-15.5-124.3 85.7-45.6 124.3-15.5c5.8 4.5 11 9.8 15.5 15.5zm39.9 65.8-18.1 21.9 1.2-28.4-26.4-10.4 27.3-7.6 1.8-28.3 15.6 23.7 27.5-7.1-17.5 22 15.3 23.9-26.7-9.7z\"/></svg>",
		}, {
			ShortName: "uk",
			Name:      "Ukrainian",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#FFDA44\" d=\"M0 85.337h512v341.326H0z\"/><path fill=\"#338AF3\" d=\"M0 85.337h512V256H0z\"/></svg>",
		}, {
			ShortName: "vi",
			Name:      "Vietnamese",
			Icon:      "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 85.333 512 341.333\"><path fill=\"#D80027\" d=\"M196.641 85.337H0v341.326h512V85.337z\"/><path fill=\"#FFDA44\" d=\"m256 157.279 22.663 69.747H352l-59.332 43.106 22.664 69.749L256 296.774l-59.332 43.107 22.664-69.749L160 227.026h73.337z\"/></svg>",
		},
	}
)
