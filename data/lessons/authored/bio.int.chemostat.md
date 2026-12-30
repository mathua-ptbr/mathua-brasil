# Crescimento microbiano em quimiostato e cinética de Monod

Um quimiostato é um recipiente bem misturado com fluxo contínuo de meio fresco e saída de cultura. Os microrganismos consomem um nutriente limitante cuja captação segue a cinética de saturação de Monod. A lavagem (washout) ocorre se a taxa de diluição exceder a taxa específica máxima de crescimento; caso contrário, o recipiente atinge um estado estacionário com substrato residual e biomassa determinados pela diluição, pelo rendimento e pelos parâmetros cinéticos.

## Hipóteses do modelo

Seja $S(t)\ge 0$ a concentração de substrato limitante e $X(t)\ge 0$ a concentração de biomassa. O meio fresco entra à taxa de diluição $D>0$ com concentração de substrato $S_0>0$, e a cultura sai à mesma taxa, de modo que o volume é constante. O crescimento usa a cinética de Monod $\mu(S)=\mu_{\max}S/(K_s+S)$ com $\mu_{\max}>0$ e constante de semissatura $K_s>0$. O rendimento de biomassa $Y>0$ converte o substrato consumido em biomassa. As equações são $\dot S=D(S_0-S)-\frac{1}{Y}\mu(S)X$ e $\dot X=(\mu(S)-D)X$.

## Crescimento de Monod e balanço do quimiostato

A taxa específica de crescimento microbiano é $\mu(S)=\frac{\mu_{\max}S}{K_s+S}$. Em $S=0$ o crescimento é nulo; em $S=K_s$ o crescimento é $\mu_{\max}/2$; quando $S\to\infty$ o crescimento satura em $\mu_{\max}$. A biomassa varia segundo $\dot X=(\mu(S)-D)X$, portanto, no estado estacionário com biomassa positiva, o crescimento deve igualar a diluição: $\mu(S^*)=D$. O substrato varia por meio da entrada $DS_0$, da saída $DS$ e do consumo $\mu(S)X/Y$. O ortante não negativo é invariante porque $S=0$ com $X>0$ dá $\dot S=DS_0>0$ e $X=0$ dá $\dot X=0$.

## Dedução

### Substrato no estado estacionário e lavagem

Impor $\mu(S^*)=D$ dá $\frac{\mu_{\max}S^*}{K_s+S^*}=D$. Resolvendo para $S^*$, obtém-se $S^*=\frac{DK_s}{\mu_{\max}-D}$ quando $D<\mu_{\max}$. À medida que $D$ se aproxima de $\mu_{\max}$ por baixo, o substrato residual $S^*$ cresce sem limite, o que significa que a diluição remove células mais rápido do que elas conseguem crescer e a cultura é lavada. Para $D\ge\mu_{\max}$ o único estado estacionário não negativo tem $X^*=0$ e $S^*=S_0$; este é o estado de lavagem. O substrato residual no recipiente é independente da concentração de entrada $S_0$ quando há biomassa presente, uma assinatura experimental útil do controle em quimiostato.

## Rendimento de biomassa e taxa de diluição

No estado estacionário positivo, substitua $\mu(S^*)=D$ na equação do substrato: $0=D(S_0-S^*)-\frac{D}{Y}X^*$. Dividindo por $D>0$, obtém-se $X^*=Y(S_0-S^*)$. Assim, a biomassa é proporcional ao substrato consumido com rendimento $Y$, e diminui à medida que a diluição eleva $S^*$. Se $S_0\le S^*$, a fórmula dá biomassa nula ou negativa, o que significa que nenhum estado estacionário positivo é viável nessa diluição; nesse caso, a cultura é lavada. Aumentar a taxa de diluição inicialmente aumenta a taxa de produção de biomassa $DX^*$, mas eventualmente reduz a concentração de biomassa à medida que as células são arrastadas. A produtividade máxima ocorre em uma taxa de diluição intermediária abaixo de $\mu_{\max}$.

## Exemplo resolvido

Sejam $\mu_{\max}=0,8$ por hora, $K_s=2$ mg/L, $D=0,4$ por hora, $S_0=20$ mg/L e $Y=0,5$. O substrato residual é $S^*=\frac{0,4\cdot 2}{0,8-0,4}=\frac{0,8}{0,4}=2$ mg/L. A biomassa é $X^*=0,5(20-2)=9$ mg/L. A taxa específica de crescimento em $S=2$ é $\mu(2)=\frac{0,8\cdot 2}{2+2}=0,4$ por hora, coincidindo com $D$. Se a taxa de diluição for elevada para 0,6, então $S^*=\frac{0,6\cdot 2}{0,8-0,6}=6$ mg/L e $X^*=0,5(20-6)=7$ mg/L. Em $D=0,8$ o denominador se anula e ocorre a lavagem.

## Contraexemplo e limitações

Em taxas de diluição iguais ou superiores a $\mu_{\max}$, a equação de Monod $\mu(S)=D$ não tem solução positiva finita; usar $S^*=DK_s/(\mu_{\max}-D)$ nesse caso dá um valor negativo ou infinito, que não tem significado. O modelo também ignora crescimento em paredes, múltiplos nutrientes, energia de manutenção e inibição por produto. Se $S_0<S^*$, a fórmula da biomassa positiva torna-se negativa, então o estado estacionário físico é a lavagem em $X=0$ e $S=S_0$, e não uma concentração negativa. Por fim, assume-se um único nutriente limitante; a colimitação exige uma lei de captação diferente.

### Erro comum

Os estudantes frequentemente pensam que uma diluição maior sempre significa mais biomassa. No modelo, $X^*=Y(S_0-S^*)$ diminui à medida que $D$ cresce, porque o substrato residual aumenta, embora a taxa volumétrica de produção de biomassa $DX^*$ possa inicialmente crescer. Outro erro é confundir a semissatura de Monod $K_s$ com o substrato residual em $D=\mu_{\max}/2$: impor $D=\mu_{\max}/2$ dá $S^*=K_s$, o que é uma verificação útil, mas não uma identidade geral. Por fim, a lavagem não significa que $S^*$ tende a zero; o recipiente retorna à concentração de alimentação $S_0$ sem células.

## Conceitos relacionados

Esta aula se apoia na saturação de Holling tipo II e na dinâmica de recursos do tipo logístico. Ela se conecta à ecologia microbiana, ao controle de bioprocessos e à competição por recursos.
