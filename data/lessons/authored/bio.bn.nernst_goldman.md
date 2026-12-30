# Potencial de membrana, equações de Nernst e Goldman

As membranas celulares separam íons carregados e são seletivamente permeáveis. No equilíbrio, a força elétrica que equilibra o gradiente químico de um único íon dá o potencial de Nernst. Quando vários íons são permeáveis simultaneamente, a voltagem de membrana estacionária é um compromisso ponderado pelas permeabilidades, dado pela equação de Goldman-Hodgkin-Katz. Essas equações relacionam gradientes de concentração e permeabilidades aos potenciais de repouso e de ação.

## Hipóteses do modelo

Considere uma membrana separando os compartimentos intracelular e extracelular à temperatura absoluta $T$. Seja $R$ a constante dos gases e $F$ a constante de Faraday, de modo que $RT/F\approx 26,7$ mV a $T\approx 310$ K. Para um íon de valência $z$ e concentrações $[X]_{out}$ e $[X]_{in}$ nas mesmas unidades, o potencial de Nernst é $E_X=\frac{RT}{zF}\ln\frac{[X]_{out}}{[X]_{in}}$. A voltagem de Goldman-Hodgkin-Katz supõe um campo elétrico constante através de uma membrana delgada, movimento independente dos íons e corrente líquida nula em regime estacionário. Apenas íons monovalentes são incluídos na versão mais simples com dois íons: $V=\frac{RT}{F}\ln\frac{P_{Na}[Na]_{out}+P_K[K]_{out}}{P_{Na}[Na]_{in}+P_K[K]_{in}}$, em que $P$ denota a permeabilidade da membrana.

## Dedução

### Potencial de equilíbrio de Nernst

No equilíbrio eletroquímico, o fluxo líquido do íon $X$ é nulo. A diferença de potencial químico $RT\ln([X]_{out}/[X]_{in})$ é equilibrada pelo trabalho elétrico $zFV$, o que dá $zFV=RT\ln([X]_{out}/[X]_{in})$ e $E_X=\frac{RT}{zF}\ln([X]_{out}/[X]_{in})$. Para um cátion monovalente com $z=1$ a 310 K, $E_X=26,7\ln([X]_{out}/[X]_{in})$ mV. Se a concentração extracelular excede a intracelular, o logaritmo é positivo e o potencial de equilíbrio é positivo no interior em relação ao exterior. Concentrações iguais dão potencial nulo. Para um íon divalente $z=2$, o denominador dobra, de modo que o potencial é metade do valor monovalente para a mesma razão de concentrações. Para um ânion $z=-1$, o sinal se inverte e o mesmo logaritmo troca de sinal.

## Voltagem de Goldman-Hodgkin-Katz

Quando sódio e potássio são ambos permeáveis, a voltagem estacionária não é nenhum dos potenciais de Nernst, mas uma média ponderada pelas permeabilidades. A equação GHK para dois cátions monovalentes é $V=\frac{RT}{F}\ln\frac{P_{Na}[Na]_{out}+P_K[K]_{out}}{P_{Na}[Na]_{in}+P_K[K]_{in}}$. A $T\approx 310$ K, isso é $V=26,7\ln\frac{P_{Na}[Na]_{out}+P_K[K]_{out}}{P_{Na}[Na]_{in}+P_K[K]_{in}}$ mV. Se $P_{Na}=0$, a fórmula se reduz ao potencial de Nernst do potássio $\frac{RT}{F}\ln([K]_{out}/[K]_{in})$. Se $P_K=0$, ela se reduz ao de Nernst do sódio. Se ambas as permeabilidades são iguais, o numerador e o denominador são concentrações combinadas e a voltagem é um logaritmo da razão das concentrações ponderadas totais. Aumentar a permeabilidade ao potássio puxa a voltagem em direção a $E_K$; aumentar a permeabilidade ao sódio puxa-a em direção a $E_{Na}$.

## Íons divalentes e potencial de repouso da membrana

A fórmula de Nernst se generaliza para qualquer valência $z$ dividindo-se por $z$. Para o cálcio, $z=2$ e $E_{Ca}=\frac{RT}{2F}\ln([Ca]_{out}/[Ca]_{in})$. Como o cálcio intracelular é tipicamente muito menor que o extracelular, o logaritmo é grande e positivo, dando um potencial de equilíbrio do cálcio fortemente positivo. Na membrana em repouso de um neurônio típico, a permeabilidade ao sódio é pequena enquanto a permeabilidade ao potássio domina, de modo que o potencial de repouso fica próximo, mas não exatamente em $E_K$, com uma pequena contribuição despolarizante do sódio. A voltagem GHK é uma condição de corrente nula em regime estacionário, não um equilíbrio para cada íon separadamente; os íons continuam a vazar e as bombas ativas mantêm os gradientes de concentração que a fórmula GHK trata como fixos.

## Exemplo resolvido

A 310 K, se o potássio é 5 mM fora e 150 mM dentro, então $E_K=26,7\ln(5/150)=26,7\ln(0,03333)\approx 26,7(-3,401)=-90,81$ mV. Se o cálcio é 2 mM fora e 0,0001 mM dentro com $z=2$, então $E_{Ca}=(26,7/2)\ln(2/0,0001)=13,35\ln(20000)\approx 13,35\cdot 9,903=132,2$ mV. Para o sódio com $[Na]_{out}=145$ mM, $[Na]_{in}=12$ mM, $P_{Na}=1$, $P_K=20$ e $[K]_{out}=5$ mM, $[K]_{in}=150$ mM, o numerador de GHK é $1\cdot 145+20\cdot 5=245$ e o denominador é $1\cdot 12+20\cdot 150=3012$, de modo que $V=26,7\ln(245/3012)=26,7\ln(0,08134)\approx 26,7(-2,509)\approx -67,0$ mV.

## Contraexemplo e limitações

A equação de Nernst se aplica a um único íon permeável quando a membrana está em equilíbrio para esse íon; em um potencial de repouso vivo, muitos íons vazam simultaneamente, de modo que a voltagem de membrana não é igual a $E_K$ nem a $E_{Na}$. A GHK supõe um campo elétrico constante e fluxos iônicos independentes, o que falha para canais multi-iônicos e transporte ativo. A faixa de validade exige concentrações positivas e um argumento positivo do logaritmo na GHK, pois as permeabilidades e concentrações são não negativas com pelo menos um termo positivo. Se as bombas ativas forem bloqueadas, os gradientes se dissipam e as previsões de G-H-K mudam com o tempo. Por fim, a temperatura aparece por meio de $RT/F$; usar 26,7 mV sem declarar 310 K fornece apenas uma aproximação nessa temperatura.

### Erro comum

Os estudantes frequentemente substituem $[K]_{in}/[K]_{out}$ em vez de fora sobre dentro, invertendo o sinal do potencial de Nernst. Outro erro é usar a equação de Nernst com $z=1$ para o cálcio; íons divalentes exigem a divisão por 2. Ao aplicar a GHK, às vezes somam as permeabilidades no denominador de forma incorreta ou multiplicam as concentrações pelas permeabilidades apenas no numerador; tanto o numerador quanto o denominador são somas ponderadas pelas permeabilidades. Por fim, podem afirmar que o potencial de repouso está em equilíbrio para todos os íons, mas apenas a corrente líquida é nula em regime estacionário.

## Conceitos relacionados

Esta aula se baseia em potencial químico e potencial elétrico. Ela conduz ao potencial de ação de Hodgkin-Huxley, à seletividade dos canais iônicos e à biofísica de membranas.
