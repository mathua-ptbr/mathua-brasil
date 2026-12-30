# Conservação de energia de Parseval e Plancherel

As identidades de Parseval e Plancherel afirmam que transformadas ortogonais preservam a energia, de modo que a energia total do sinal pode ser calculada tanto no domínio do tempo quanto no domínio da frequência. O fator de normalização depende da convenção da transformada. Verificar esse fator evita erros de fator de $N$ e de fator de $2\pi$ em cálculos espectrais.

## Definição

Para uma sequência de comprimento $N$ com DFT $X[k]$, a relação de Parseval é $\sum_{n=0}^{N-1}|x[n]|^2=\frac{1}{N}\sum_{k=0}^{N-1}|X[k]|^2$. Para um sinal de tempo contínuo com transformada $X(\omega)$ usando frequência angular, o teorema de Plancherel é $\int_{-\infty}^{\infty}|x(t)|^2\,dt=\frac{1}{2\pi}\int_{-\infty}^{\infty}|X(\omega)|^2\,d\omega$. Para um sinal periódico de tempo discreto com componentes de frequência em frequências harmônicas distintas, a potência média total é igual à soma das potências médias quadráticas de cada componente ortogonal.

## Identidade de energia da DFT

Se uma DFT de $N$ pontos tem magnitude $A$ em exatamente $M$ bins e zero em todos os outros, então o numerador da energia no domínio da frequência é $MA^2$. Dividindo por $N$, obtém-se a energia no domínio do tempo $MA^2/N$. O fator $1/N$ surge porque cada vetor da base da DFT tem norma ao quadrado igual a $N$. Dobrar o número de bins ativos dobra a energia no domínio do tempo se a magnitude dos bins for mantida fixa.

## Plancherel para sinais de tempo contínuo

Para uma exponencial bilateral $x(t)=Ae^{-a|t|}$ com $a>0$, o quadrado da magnitude é $A^2e^{-2a|t|}$ e a integração direta no tempo fornece a energia $2\int_0^{\infty}A^2e^{-2at}\,dt=A^2/a$. O teorema de Plancherel fornece o mesmo número após integrar $|X(\omega)|^2=4A^2a^2/(a^2+\omega^2)^2$ com o fator $1/(2\pi)$. A igualdade exige integrabilidade quadrática para que ambas as integrais convirjam.

## Potência de senoides ortogonais

Para uma sequência periódica $x[n]=A\cos(\Omega n)+B\sin(\Omega n)$ com $0<\Omega<\pi$, o cosseno e o seno são ortogonais ao longo de um período e cada um tem média quadrática $1/2$. A potência média é, portanto, $(A^2+B^2)/2$. Esta é a forma de Parseval para sinais periódicos: a potência é igual à soma dos quadrados das amplitudes das componentes da série de Fourier dividida por dois para senoides reais.

## Dedução

Expanda $\sum_n|x[n]|^2$ usando a DFT inversa $x[n]=\frac{1}{N}\sum_k X[k]e^{j2\pi kn/N}$. A soma dupla contém $\frac{1}{N^2}\sum_{n}e^{j2\pi(k-m)n/N}$, que é igual a $1/N$ quando $k=m$ e zero caso contrário, pela ortogonalidade das raízes da unidade. Isso reduz a soma dupla a $\frac{1}{N}\sum_k|X[k]|^2$. Para tempo contínuo, a ortogonalidade análoga de $e^{j\omega t}$ é escrita com a medida de Plancherel $d\omega/(2\pi)$, o que explica o prefator.

## Exemplo resolvido

Considere uma DFT de $N=4$ cuja magnitude é 3 em exatamente dois bins e zero nos demais. Parseval fornece a energia no tempo $2\times3^2/4=18/4=4,5$. Para $x(t)=5e^{-2|t|}$, a energia no domínio do tempo é $5^2/2=12,5$. Para $x[n]=3\cos(\Omega n)+4\sin(\Omega n)$, a potência média é $(3^2+4^2)/2=25/2=12,5$.

## Contraexemplo

Se alguém omitir o fator $1/N$ na identidade da DFT para o primeiro exemplo, a energia calculada passa a ser $2\times9=18$ em vez de 4,5, com erro de um fator de quatro. O fator ausente não é uma contabilidade opcional: os vetores da base da DFT de quatro pontos têm norma ao quadrado igual a quatro, de modo que a soma no domínio da frequência mede a energia multiplicada por $N$ antes da normalização.

### Erro comum

Os erros usuais são misturar a normalização $1/N$ da DFT com o fator $1/(2\pi)$ da transformada contínua e usar espectros unilaterais sem multiplicar por dois de forma adequada. Para senoides reais periódicas, outro erro comum é usar a amplitude ao quadrado em vez de metade da amplitude ao quadrado para a média quadrática de um cosseno ou seno de período completo.

## Conceitos relacionados

Esta aula se apoia em Transformada discreta de Fourier e convolução circular e Produtos internos. Ela prepara para Autocorrelação e densidade espectral de potência de Wiener-Khinchin e Transformada de Fourier de curto tempo e resolução tempo-frequência.
