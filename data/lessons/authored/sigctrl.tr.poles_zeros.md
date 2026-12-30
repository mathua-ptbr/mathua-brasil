# Polos, zeros e resposta em frequência geométrica

Uma função de transferência racional é construída a partir de fatores de polos e zeros cujas distâncias a uma frequência de teste determinam o módulo geometricamente. Cada polo puxa o módulo para baixo com a distância inversa, enquanto cada zero o empurra para cima com a distância direta. Essa interpretação geométrica conecta as posições dos polos e zeros a filtros e projetos de controle.

## Definição

Escreva uma função de transferência racional na forma fatorada $H(s)=K\frac{\prod_{i}(s-z_i)}{\prod_{j}(s-p_j)}$ para tempo contínuo ou $H(z)=K\frac{\prod_{i}(1-z_i z^{-1})}{\prod_{j}(1-p_j z^{-1})}$ para tempo discreto. O módulo no eixo imaginário $s=j\omega$ é $|H(j\omega)|=|K|\frac{\prod_i|j\omega-z_i|}{\prod_j|j\omega-p_j|}$. No círculo unitário $z=e^{j\Omega}$, o módulo discreto é $|K|\frac{\prod_i|e^{j\Omega}-z_i|}{\prod_j|e^{j\Omega}-p_j|}$ para fatores escritos em potências positivas de $z$. Os polos devem estar na região de estabilidade para um sistema causal estável; os zeros podem estar em qualquer lugar.

## Distância geométrica a polos e zeros reais

Para um passa-baixas de primeira ordem $H(s)=K/(s+p)$ com $p>0$, a distância de $j\omega$ ao polo em $-p$ é $\sqrt{p^2+\omega^2}$. Portanto, $|H(j\omega)|=K/\sqrt{p^2+\omega^2}$. Na frequência zero, o ganho é $K/p$; na frequência de canto $\omega=p$, é $K/(p\sqrt2)$, que está 3 dB abaixo do ganho em corrente contínua.

## Módulo de uma rede de avanço a partir das distâncias ao zero e ao polo

Para uma rede de avanço $H(s)=K(s+z)/(s+p)$ com $z,p$ reais positivos, o módulo é $K\sqrt{z^2+\omega^2}/\sqrt{p^2+\omega^2}$. A distância do numerador cresce com a frequência e reforça as altas frequências, enquanto a distância do denominador acaba por atenuá-las. Se $z<p$, a rede fornece avanço de fase na faixa de frequências entre os dois cantos, enquanto o ganho em alta frequência se aproxima de $K$.

## Módulo em tempo discreto no círculo unitário

Para $H(z)=K/(1-rz^{-1})$ com polo real $r$ dentro do círculo unitário, o módulo é $|K|/|1-re^{-j\Omega}|$. Em $\Omega=\pi$, o ponto $z=-1$ está a uma distância $1+r$ do polo, então o módulo é $K/(1+r)$. Em $\Omega=0$, a distância é $1-r$, o que dá um módulo maior $K/(1-r)$ quando $0<r<1$.

## Dedução

Fatore $H(j\omega)$ em seus fatores complexos de numerador e denominador. O módulo de um produto ou quociente é o produto ou quociente dos módulos. Para um polo real em $-p$, $|j\omega+p|=\sqrt{p^2+\omega^2}$, e para um zero real em $-z$, $|j\omega+z|=\sqrt{z^2+\omega^2}$. Em tempo discreto, escreva $z=e^{j\Omega}$ e use $|1-re^{-j\Omega}|^2=1-2r\cos\Omega+r^2$, que é igual a $(1+r)^2$ em $\Omega=\pi$ e a $(1-r)^2$ em $\Omega=0$.

## Exemplo resolvido

Para $H(s)=10/(s+3)$ em $\omega=4$, o módulo é $10/\sqrt{9+16}=10/5=2,00$. Para $H(s)=6(s+2)/(s+5)$ em $\omega=3$, $|H(j3)|=6\sqrt{4+9}/\sqrt{25+9}=6\sqrt{13}/\sqrt{34}\approx6(3,6056)/5,8310\approx3,71$. Para $H(z)=12/(1-0,5z^{-1})$ em $\Omega=\pi$, o módulo é $12/(1+0,5)=8,00$.

## Contraexemplo

É errado substituir o módulo $|p+j\omega|$ pela soma real $p+\omega$. Para $H(s)=5/(s+4)$ em $\omega=3$, o módulo verdadeiro é $5/\sqrt{16+9}=5/5=1,00$, enquanto a soma real errônea dá $5/7\approx0,71$. A geometria no plano complexo exige a distância euclidiana do ponto de teste ao polo ou zero, e não a soma das coordenadas.

### Erro comum

Um erro comum é tratar um polo em $s=-p$ como se estivesse em $+p$, colocando o canto na frequência errada, ou esquecer a raiz quadrada na distância geométrica. Em tempo discreto, misturar potências positivas e negativas de $z$ pode substituir $1-rz^{-1}$ por $z-r$ e deslocar o módulo por $|z|=1$, o que por acaso preserva o módulo no círculo unitário, mas altera os sinais nas verificações de fase e de corrente contínua se usado de forma inconsistente.

## Conceitos relacionados

Esta aula se apoia em Transformada de Laplace bilateral e regiões de convergência e Transformada Z e regiões de convergência discretas. Ela prepara Sistemas de fase mínima e passa-tudo, Regras e assíntotas do lugar das raízes de Evans e Assíntotas de módulo e fase de Bode.
