# Transformada de Fourier em tempo contínuo e dualidade

A transformada de Fourier em tempo contínuo decompõe um sinal absolutamente integrável em exponenciais complexas indexadas pela frequência angular. Ela converte convolução em multiplicação e derivação em multiplicação por $j\omega$. A dualidade e os pares de transformadas geométricas permitem obter muitos espectros a partir de uma pequena tabela.

## Definição

Para um sinal absolutamente integrável $x:\mathbb{R}\to\mathbb{C}$, a transformada de Fourier é $X(\omega)=\int_{-\infty}^{\infty}x(t)e^{-j\omega t}\,dt$ com frequência angular $\omega$ em radianos por segundo. Quando $X$ também é integrável, a transformada inversa é $x(t)=\frac{1}{2\pi}\int_{-\infty}^{\infty}X(\omega)e^{j\omega t}\,d\omega$. As propriedades da transformada incluem linearidade, deslocamento no tempo $x(t-t_0)\leftrightarrow e^{-j\omega t_0}X(\omega)$, derivação $dx/dt\leftrightarrow j\omega X(\omega)$ no sentido das distribuições e a relação de dualidade entre um pulso no domínio do tempo e um espectro com forma de sinc.

## Integrais de Fourier de exponenciais e pulsos sinc

A exponencial bilateral $x(t)=Ae^{-a|t|}$ com $a>0$ tem transformada $X(\omega)=2Aa/(a^2+\omega^2)$. Seu valor em $\omega=0$ é a área total $2A/a$. Um pulso sinc escalonado $x(t)=A\,\mathrm{sinc}(at)$ com $\mathrm{sinc}(u)=\sin(\pi u)/(\pi u)$ normalizado tem área $A/a$, pois a substituição $v=at$ fatora $1/a$ e o sinc normalizado integra um. Ambos os pares mostram que a duração do pulso e a largura espectral trocam de forma inversa.

## Dualidade e propriedades da derivada

A propriedade da derivada multiplica a transformada por $j\omega$: se $x(t)$ é absolutamente contínua e sua derivada é integrável, então $\mathcal{F}\{x'(t)\}=j\omega X(\omega)$. O módulo dessa transformada em uma frequência é $|\omega||X(\omega)|$. A dualidade troca os papéis do tempo e da frequência; um pulso retangular largo se transforma em um sinc estreito e um pulso temporal estreito se transforma em um sinc largo.

## Valor DC e módulo espectral

Fazendo $\omega=0$ obtém-se $X(0)=\int x(t)\,dt$, a área com sinal ou complexa sob o sinal. Para sinais reais pares a transformada é real e par, de modo que nenhum cálculo de fase é necessário. Para uma exponencial causal $Ae^{-at}u(t)$, $X(\omega)=A/(a+j\omega)$ e seu módulo decai como $A/|\omega|$ em frequências altas.

## Dedução

Para $Ae^{-a|t|}$, separe a integral em tempos negativo e positivo: $X(\omega)=A\int_0^{\infty}e^{-(a+j\omega)t}\,dt+A\int_{-\infty}^{0}e^{(a-j\omega)t}\,dt$, que resulta em $A/(a+j\omega)+A/(a-j\omega)=2Aa/(a^2+\omega^2)$. Para a propriedade da derivada, integre por partes: $\int x'(t)e^{-j\omega t}\,dt=[x(t)e^{-j\omega t}]_{-\infty}^{\infty}+j\omega\int x(t)e^{-j\omega t}\,dt$; os termos de fronteira se anulam para um sinal absolutamente contínuo que tende a zero no infinito, restando $j\omega X(\omega)$.

## Exemplo resolvido

Para $x(t)=4e^{-2|t|}$, o valor DC é $X(0)=2\times4/2=4,00$. Para $x(t)=9\,\mathrm{sinc}(3t)$, a área total é $X(0)=9/3=3,00$. Para $x(t)=6e^{-2t}u(t)$ a transformada é $X(\omega)=6/(2+j\omega)$, então a transformada de $x'(t)$ em $\omega=4$ tem módulo $6\times4/\sqrt{2^2+4^2}=24/\sqrt{20}\approx5,37$.

## Contraexemplo

Aplicar a propriedade da derivada de forma ingênua ao degrau unitário $x(t)=u(t)$ dá $j\omega X(\omega)=j\omega(\pi\delta(\omega)+1/(j\omega))=1$ fora da origem, o que ignora o impulso $\pi\delta(\omega)$ e as sutilezas distribucionais em $\omega=0$. A propriedade da derivada usual pressupõe uma função com derivada integrável e sem salto; $u(t)$ salta de uma unidade na origem e sua derivada verdadeira é $\delta(t)$.

### Erro comum

Os erros usuais são esquecer o fator $2\pi$ ao converter entre frequência angular e frequência ordinária, usar a fórmula da transformada direta para a inversa sem inverter o sinal do expoente e confundir o módulo com a transformada real com sinal. Para uma entrada exponencial complexa, tome sempre o módulo do número complexo $X(\omega)$, não apenas sua parte real.

## Conceitos relacionados

Esta aula se apoia em Exponenciais complexas como autofunções de sistemas LIT e transformadas de Fourier. Ela prepara para a Transformada de Fourier em tempo discreto e periodicidade espectral, a conservação de energia de Parseval e Plancherel e a densidade espectral de potência de Wiener-Khinchin.
