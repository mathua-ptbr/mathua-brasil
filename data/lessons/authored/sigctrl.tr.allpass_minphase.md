# Sistemas de fase mínima e passa-tudo

Os sistemas passa-tudo têm magnitude unitária em todas as frequências e, portanto, alteram apenas a fase e o atraso de grupo. Os sistemas de fase mínima não têm zeros fora da região estável e alcançam o menor atraso de fase entre sistemas com a mesma resposta de magnitude. Refletir zeros de fase não mínima em relação ao círculo unitário ou ao eixo imaginário com a escala adequada produz um parceiro de fase mínima com magnitude idêntica.

## Definição

Uma função de transferência de tempo discreto, causal e estável, do tipo passa-tudo tem polos dentro do círculo unitário e zeros fora ou dentro, em posições espelhadas conjugadas recíprocas, de modo que $|H(e^{j\Omega})|=1$ para todo $\Omega$. A seção passa-tudo real de primeira ordem é $H(z)=\frac{z^{-1}-a}{1-az^{-1}}$ com $|a|<1$. Um sistema de tempo discreto é de fase mínima quando todos os seus zeros e polos estão estritamente dentro do círculo unitário para um sistema causal estável; um sistema de fase mínima de tempo contínuo tem todos os zeros e polos no semiplano esquerdo aberto. Refletir um zero externo em $z_0$ para $1/z_0$ e multiplicar por $|z_0|$ preserva a magnitude no círculo unitário.

## Resposta ao impulso passa-tudo a partir de uma seção de primeira ordem

Reescrever $H(z)=\frac{z^{-1}-a}{1-az^{-1}}$ dá $H(z)=-a+\frac{(1-a^2)z^{-1}}{1-az^{-1}}$. Assim, a resposta ao impulso tem $h[0]=-a$ e $h[n]=(1-a^2)a^{n-1}$ para $n\ge1$. A cauda decai geometricamente quando $|a|<1$, e a propriedade passa-tudo vale em todas as frequências, ainda que a resposta ao impulso não seja simétrica.

## Atraso de grupo de uma seção passa-tudo

Para o passa-tudo de primeira ordem com coeficiente real $a$ e $|a|<1$, o atraso de grupo é $\tau(\Omega)=\frac{1-a^2}{1-2a\cos\Omega+a^2}$. Em $\Omega=0$ isso se simplifica para $\frac{1+a}{1-a}$. O atraso é positivo em todas as frequências e cresce sem limite quando $a\to1^-$, o que explica por que as seções passa-tudo são usadas para equalização de fase sem alterar o espectro de magnitude.

## Reflexão de fase mínima e ganho em corrente contínua

Considere $H(z)=\frac{1-z_0z^{-1}}{1-pz^{-1}}$ com zero externo $z_0>1$ e polo interno $|p|<1$. Seu parceiro de fase mínima é $H_{\min}(z)=\frac{z_0(1-z_0^{-1}z^{-1})}{1-pz^{-1}}$. Os dois têm magnitude idêntica no círculo unitário porque $|1-z_0e^{-j\Omega}|=z_0|1-z_0^{-1}e^{-j\Omega}|$. Em corrente contínua, o ganho de fase mínima é $(z_0-1)/(1-p)$.

## Dedução

Para a seção passa-tudo, multiplique numerador e denominador por $|1-az^{-1}|$ em $|z|=1$ e observe que $z^{-1}-a=-az^{-1}(1-a^{-1}z)$ fornece magnitude recíproca quando $|a|\ne1$; a expansão direta e $|z|=1$ resultam em módulo unitário. A divisão longa algébrica produz a expansão da resposta ao impulso $h[0]=-a$ mais a cauda geométrica. O atraso de grupo é a derivada negativa da fase em relação a $\Omega$; derivar $\arg H(e^{j\Omega})=\arg(e^{-j\Omega}-a)-\arg(1-ae^{-j\Omega})$ fornece a fórmula racional apresentada. A reflexão de fase mínima decorre de fatorar $|1-z_0e^{-j\Omega}|=z_0|z_0^{-1}-e^{-j\Omega}|$ e usar a simetria do módulo.

## Exemplo resolvido

Para $a=0.5$ e $N=3$, a amostra da resposta ao impulso passa-tudo é $(1-0.25)(0.5)^{2}=0.75\times0.25=0.1875\approx0.19$. Em $\Omega=0$, a mesma seção tem atraso de grupo $(1+0.5)/(1-0.5)=3.00$. Para um zero externo $z_0=4$ e polo interno $p=0.5$, o parceiro de fase mínima tem ganho em corrente contínua $(4-1)/(1-0.5)=6.00$.

## Contraexemplo

Se alguém substituir $1-4z^{-1}$ pelo fator refletido sem escala $1-0.25z^{-1}$, a magnitude em $\Omega=0$ cai de $|1-4|=3$ para $|1-0.25|=0.75$, um fator quatro vezes menor. O fator de escala $z_0=4$ é necessário para preservar a resposta de magnitude. Enquanto isso, escolher $|a|>1$ na seção passa-tudo produz um polo fora do círculo unitário, de modo que, embora a magnitude no círculo unitário ainda seja um, o sistema causal é instável e não é um filtro passa-tudo realizável válido.

### Erro comum

Um equívoco frequente é acreditar que um filtro passa-tudo altera a amplitude ou que um sistema de fase mínima tem o menor atraso de grupo em todas as frequências. A fase mínima garante que não há zeros na região proibida e é equivalente ao menor atraso de fase para uma dada magnitude, não necessariamente a um atraso constante. Outro erro é refletir um zero sem o fator de escala, o que altera o ganho.

## Conceitos relacionados

Esta aula se baseia em Polos, zeros e resposta de frequência geométrica. Ela prepara Atrasos de tempo e limitações de zeros no semiplano direito e Filtros digitais FIR de fase linear.
