# Modelo de condutância de Hodgkin-Huxley para potenciais de ação

O modelo de Hodgkin-Huxley explica os potenciais de ação nervosos com condutâncias de sódio e potássio dependentes de voltagem e um capacitor de membrana. Cada condutância de canal iônico é escrita como uma condutância máxima multiplicada por variáveis de portão elevadas a potências, com os portões obedecendo a uma cinética de primeira ordem dependente de voltagem. O sistema resultante de equações diferenciais não lineares reproduz o comportamento de limiar, disparo e refratário.

## Hipóteses do modelo

Seja $V(t)$ o potencial de membrana em mV em relação ao repouso e $C$ a capacitância de membrana por área. O balanço de corrente da membrana é $C\frac{dV}{dt}=I_{ext}-I_{ion}$, em que $I_{ion}$ soma as correntes de sódio, potássio e de fuga. Cada corrente iônica tem forma ôhmica $I_X=g_X(V-E_X)$ com potencial de reversão $E_X$. A condutância de sódio é $g_{Na}=\bar g_{Na}m^3h$ e a de potássio é $g_K=\bar g_K n^4$; a de fuga é constante $g_L$. Cada variável de portão $u$ obedece a $\frac{du}{dt}=\alpha_u(V)(1-u)-\beta_u(V)u$. A temperatura, as concentrações iônicas e os potenciais de reversão são tratados como parâmetros fixos enquanto os canais abrem e fecham.

## Modelo de condutância de Hodgkin-Huxley

A corrente iônica total é $I_{ion}=g_{Na}(V-E_{Na})+g_K(V-E_K)+g_L(V-E_L)$ com $g_{Na}=\bar g_{Na}m^3h$ e $g_K=\bar g_K n^4$. A equação da membrana é $C\frac{dV}{dt}=I_{ext}-I_{ion}$. Os expoentes três para $m$ e quatro para $n$ surgem do portão independente das subunidades e tornam a condutância uma função íngreme das variáveis de portão. A ativação do sódio $m$ abre rapidamente na despolarização, enquanto a inativação $h$ fecha mais lentamente, produzindo uma corrente de sódio transitória. A ativação do potássio $n$ abre mais lentamente e permanece aberta durante a repolarização. Os potenciais de reversão satisfazem $E_{Na}>0>E_K$ em relação ao potencial de repouso, de modo que abrir canais de sódio despolariza enquanto abrir canais de potássio hiperpolariza. Em voltagem estacionária, as variáveis de portão se aproximam de $m_\infty=\alpha_m/(\alpha_m+\beta_m)$ e de forma análoga para $h$ e $n$.

## Dedução

### Variáveis de portão e ativação em regime estacionário

Cada variável de portão obedece a $\frac{du}{dt}=\alpha_u(V)(1-u)-\beta_u(V)u=[\alpha_u(V)(1-u)-\beta_u(V)u]$. Com $V$ fixo, a equação é linear: no regime estacionário $u_\infty=\frac{\alpha_u}{\alpha_u+\beta_u}$ e a taxa de transição é $\tau_u=\frac{1}{\alpha_u+\beta_u}$. A solução a partir de $u_0$ inicial é $u(t)=u_\infty+(u_0-u_\infty)e^{-t/\tau_u}$. Se a taxa de abertura $\alpha$ excede a taxa de fechamento $\beta$, a ativação estacionária fica acima de um meio; se forem iguais, é um meio. A dependência de $\alpha$ e $\beta$ com a voltagem torna $u_\infty(V)$ sigmoidal e $\tau_u(V)$ em forma de sino em muitos modelos de canais. Taxas mais rápidas dão constantes de tempo menores e resposta de portão mais rápida.

## Corrente de sódio e constante de tempo do portão

A corrente de sódio é $I_{Na}=\bar g_{Na}m^3(V-E_{Na})$ quando a inativação é mantida em um, ou, mais geralmente, $I_{Na}=\bar g_{Na}m^3h(V-E_{Na})$. Para $m$ e $V$ fixos, a corrente é linear na força motriz $V-E_{Na}$ e se inverte em $V=E_{Na}$. Como a condutância é cúbica no portão de ativação $m$, pequenas variações em $m$ próximas de 0,5 produzem variações desproporcionalmente grandes na condutância: dobrar $m$ de 0,5 para 1 multiplica $m^3$ por oito. A constante de tempo do portão $\tau=1/(\alpha+\beta)$ determina quão rapidamente o portão responde a um degrau de voltagem imposto. Por exemplo, com $\alpha=0,4$ por ms e $\beta=0,6$ por ms, $m_\infty=0,4/1,0=0,4$ e $\tau=1$ ms.

## Exemplo resolvido

Tome $\bar g_{Na}=120$ mS/cm$^2$, $m=0,5$, $V=-20$ mV e $E_{Na}=60$ mV. Então $I_{Na}=120\cdot(0,5)^3\cdot(-20-60)=120\cdot 0,125\cdot(-80)=-1200$ $\mu$A/cm$^2$, uma corrente negativa de entrada. Com $\alpha=0,4$ por ms e $\beta=0,6$ por ms, $m_\infty=0,4/(0,4+0,6)=0,4$ e $\tau_m=1/(0,4+0,6)=1$ ms. Partindo de $m=0$, após uma constante de tempo $m(1\text{ ms})=0,4(1-e^{-1})\approx 0,4\cdot 0,632=0,2528$. Em $m=0,8$, o termo cúbico é 0,512, então a mesma força motriz produz uma corrente muito maior do que em $m=0,5$.

## Contraexemplo e limitações

O modelo completo de Hodgkin-Huxley tem muitas funções de taxa empíricas dependentes de voltagem ajustadas a dados do axônio gigante de lula a uma temperatura específica; esses parâmetros não devem ser aplicados sem alteração a outras espécies ou temperaturas sem escalonamento. A corrente de sódio cúbica simplificada $\bar g_{Na}m^3(V-E_{Na})$ omite a inativação $h$ e se aplica apenas quando $h$ está próximo de um; a corrente de sódio real se inativa durante a despolarização sustentada, produzindo o período refratário. O modelo também trata a membrana como um único compartimento isopotencial e ignora a propagação espacial ao longo do axônio. Por fim, as equações determinísticas de Hodgkin-Huxley desprezam o ruído dos canais, que importa em neurônios pequenos e no limiar.

### Erro comum

Os estudantes frequentemente pensam que as variáveis de portão representam diretamente as probabilidades de canal aberto, ignorando os expoentes. A condutância de sódio é proporcional a $m^3h$, não a $m$, então $m=0,5$ dá apenas um oitavo da ativação máxima antes do fator $h$. Outro erro é escrever $I=g(V+E)$ em vez de $I=g(V-E)$; a corrente se inverte em $V=E$. Por fim, podem calcular a ativação estacionária como $\beta/(\alpha+\beta)$ em vez de $\alpha/(\alpha+\beta)$, trocando os papéis de abertura e fechamento.

## Conceitos relacionados

Esta aula se apoia em potenciais de Nernst e transientes RC. Ela leva à redução de FitzHugh-Nagumo, aos modelos de integração e disparo e à teoria da excitabilidade neural.
